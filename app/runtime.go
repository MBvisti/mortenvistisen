package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"mortenvistisen/assets"
	"mortenvistisen/clients/mailclients"
	"mortenvistisen/clients/objectstorage"
	"mortenvistisen/config"
	"mortenvistisen/domains"
	"mortenvistisen/handlers"
	"mortenvistisen/middleware"
	"mortenvistisen/payloads"
	"mortenvistisen/resources"
	"mortenvistisen/routes"
	"mortenvistisen/services"

	"github.com/mbvlabs/andurel/pkg/anduin"
	"github.com/mbvlabs/andurel/pkg/inertia"
	"github.com/mbvlabs/andurel/pkg/kiks"
	"github.com/mbvlabs/andurel/pkg/lifecycle"
	"github.com/mbvlabs/andurel/pkg/postmand"
	"github.com/mbvlabs/andurel/pkg/routing"
	"github.com/mbvlabs/andurel/pkg/storage"
	"github.com/mbvlabs/andurel/pkg/telemetry"
)

type App struct {
	Config  config.Config
	DB      storage.Connection
	Handler http.Handler
	Server  anduin.Server

	closers lifecycle.Stack
}

// New builds the web process. Each dependency registers its cleanup as soon as
// it exists, so a failure part way through releases everything built so far.
func New(ctx context.Context, cfg config.Config) (_ *App, err error) {
	if cfg.Session.CookieDomain != "" {
		return nil, errors.New("app: session cookies must be host-only; unset SESSION_COOKIE_DOMAIN")
	}
	if err := validateEmailConfig(cfg.Mail, cfg.App); err != nil {
		return nil, err
	}

	hosts, err := routing.NewHosts(cfg.App.Hosts)
	if err != nil {
		return nil, fmt.Errorf("app: configure hosts: %w", err)
	}

	app := &App{Config: cfg}
	defer func() {
		if err != nil {
			err = errors.Join(err, app.Close(context.WithoutCancel(ctx)))
		}
	}()

	tel, err := newTelemetry(ctx, cfg.App, cfg.Telemetry)
	if err != nil {
		return nil, err
	}
	app.closers.Add(tel.Shutdown)

	db, err := storage.NewPostgres(ctx, cfg.Database, storage.WithTelemetry(tel))
	if err != nil {
		return nil, err
	}
	app.DB = db
	app.closers.Add(func(context.Context) error { return db.Close() })

	cacheStore, err := cfg.Cache.Store()
	if err != nil {
		return nil, err
	}
	app.closers.Add(func(context.Context) error { return cacheStore.Close() })

	queueInsert, err := storage.NewQueueInsert(db, cfg.QueueInsert.Config)
	if err != nil {
		return nil, err
	}

	transactor := storage.NewTransactor(db)
	users := domains.NewUsers(db)
	tokens := domains.NewTokens(db)
	articles := domains.NewArticles(db)
	tags := domains.NewTags(db)
	projects := domains.NewProjects(db)
	newsletters := domains.NewNewsletters(db)
	subscribers := domains.NewSubscribers(db)
	coverStore, err := newCoverStore(ctx, cfg.R2)
	if err != nil {
		return nil, err
	}
	media := services.NewMedia(coverStore, queueInsert, cfg.R2.MaxUploadBytes)

	identity := services.NewIdentity(
		transactor,
		users,
		tokens,
		queueInsert,
		cfg.Auth,
		cfg.Mail,
		hosts,
	)

	renderer, err := NewRenderer(cfg, hosts)
	if err != nil {
		return nil, err
	}

	jar, err := newJar(cfg.App, cfg.Session)
	if err != nil {
		return nil, err
	}

	assetsHandler, err := handlers.NewAssetsHandler(cfg.App, articles, projects, newsletters)
	if err != nil {
		return nil, err
	}

	router := anduin.NewRouter(
		anduin.WithHosts(hosts),
		anduin.WithErrorHandler(handlers.MapError(renderer)),
		anduin.WithTelemetry(tel),
	)
	router.Host(config.HostAdmin).Isolate()
	// Global CORS trusts explicit CORS_ALLOWED_ORIGINS only. Application host
	// origins stay out: a sibling host must not be able to read authenticated
	// responses. The middleware stays installed with an empty list so the
	// policy is visible next to the rest of the chain.
	cors := anduin.DefaultCORS(cfg.HTTP.CORSAllowedOrigins...)
	// Vite build files are public and answer with their own uncredentialed CORS
	// from handlers.AssetsHandler.
	cors.Skipper = isViteAssetRequest
	csrf := anduin.DefaultCSRF(
		cfg.HTTP.CSRFStrategy,
		cfg.App.IsProduction(),
		anduin.MergeOrigins(cfg.App.Origins(), cfg.HTTP.CSRFTrustedOrigins)...,
	)
	// SESSION_COOKIE_DOMAIN shares the CSRF cookie across hosts with the session
	// cookie. Empty keeps the cookie host-only.
	csrf.CookieDomain = cfg.Session.CookieDomain
	bearerSkipper := anduin.SkipCSRFForBearer(routes.APIPrefix, cfg.Session.Name)
	csrf.Skipper = func(ctx context.Context) bool {
		return anduin.RequestHost(ctx) == config.HostAdmin || bearerSkipper(ctx) || isSafeViteAssetRequest(ctx) ||
			isCLIArticlePatch(anduin.Request(ctx), cfg.Session.Name)
	}
	adminCSRF := anduin.DefaultCSRF(cfg.HTTP.CSRFStrategy, cfg.App.IsProduction(), cfg.App.Hosts[config.HostAdmin].Origins()...)
	adminCSRF.Skipper = func(ctx context.Context) bool {
		return anduin.RequestHost(ctx) != config.HostAdmin
	}

	router.Use(
		anduin.Recover(),
		anduin.RealIP(cfg.HTTP.TrustedProxies...),
		anduin.Telemetry(tel),
		middleware.DenyFraming(config.HostAdmin),
		adminResponsePolicy,
		jar.Middleware(),
		renderer.Middleware(),
		anduin.CORS(cors),
		limitRequestBody(2*cfg.R2.MaxUploadBytes+5<<20),
		anduin.CSRF(csrf),
		anduin.CSRF(adminCSRF),
	)

	handlers.NewPagesHandler(renderer, articles, projects, newsletters, tags).Register(router)
	assetsHandler.Register(router)
	handlers.NewAuthHandler(identity, renderer, cacheStore, hosts).Register(router)
	handlers.NewAPIHandler(newReadiness(db, renderer)).Register(router)
	admin := []anduin.Middleware{middleware.AuthOnly(users, hosts), middleware.AdminOnly}
	handlers.NewAdminDashboardHandler(services.NewDashboard(subscribers, articles, newsletters), renderer).Register(router, admin...)
	handlers.NewAdminJobsHandler(domains.NewJobs(db, queueInsert), renderer).Register(router, admin...)
	handlers.NewTagsHandler(tags, renderer).Register(router, admin...)
	handlers.NewProjectsHandler(projects, services.NewProjectService(projects, transactor, media), renderer, cfg.R2.MaxUploadBytes).Register(router, admin...)
	publication := services.NewArticlePublicationQueue(articles, queueInsert, cfg.App.BaseURL(), cfg.Mail.DefaultSenderSignature)
	articleService := services.NewArticleService(articles, tags, transactor, media, publication)
	handlers.NewArticlesHandler(articles, tags, articleService, renderer, cfg.R2.MaxUploadBytes).Register(router, admin...)
	handlers.NewAPIArticlesHandler(articleService, cfg.App.APIBasicAuthUsername, cfg.App.APIBasicAuthPassword).Register(router)
	confirmation := services.NewSubscriberConfirmation(subscribers, transactor, queueInsert,
		cfg.Auth.TokenSigningKey, cfg.Mail.DefaultSenderSignature, routes.SubscriberConfirmationNew.FullURL(hosts))
	handlers.NewSubscriptionsHandler(confirmation, renderer, cacheStore).Register(router)
	handlers.NewAdminSubscribersHandler(subscribers, confirmation, renderer).Register(router, admin...)
	handlers.NewAdminNewslettersHandler(newsletters, services.NewNewsletterService(newsletters, transactor, media),
		renderer, cfg.R2.MaxUploadBytes).Register(router, admin...)

	app.Handler = router.Handler()
	if cfg.HTTP.Compress {
		// Compress wraps the router rather than the middleware chain so that
		// ErrorHandler pages are compressed too.
		app.Handler = anduin.Compress(app.Handler)
	}
	app.Server = anduin.NewServer(
		ctx,
		cfg.HTTP.Host,
		cfg.HTTP.Port,
		app.Handler,
		anduin.WithTimeouts(
			cfg.HTTP.IdleTimeout,
			cfg.HTTP.ReadTimeout,
			cfg.HTTP.WriteTimeout,
		),
	)

	return app, nil
}

func adminResponsePolicy(next anduin.Handler) anduin.Handler {
	return func(ctx context.Context) error {
		if anduin.RequestHost(ctx) == config.HostAdmin {
			anduin.SetHeader(ctx, "X-Robots-Tag", "noindex, nofollow")
			anduin.SetHeader(ctx, "Cache-Control", "private, no-store")
		}
		return next(ctx)
	}
}

// Legacy CSRF forms may be parsed before their handler runs. Limit the stream
// first, including when the client did not provide a Content-Length.
func limitRequestBody(limit int64) anduin.Middleware {
	return func(next anduin.Handler) anduin.Handler {
		return func(ctx context.Context) error {
			req := anduin.Request(ctx)
			switch req.Method {
			case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
				if req.ContentLength > limit {
					return anduin.Errorf(http.StatusRequestEntityTooLarge, "Request body is too large.")
				}
				req.Body = http.MaxBytesReader(anduin.ResponseWriter(ctx), req.Body, limit)
			}
			return next(ctx)
		}
	}
}

// The Basic-auth metadata endpoint is also consumed by non-browser clients.
// Keep browsers and session-cookie requests in the standard CSRF policy.
func isCLIArticlePatch(req *http.Request, sessionCookie string) bool {
	if req == nil || req.Method != http.MethodPatch {
		return false
	}
	slug, ok := strings.CutPrefix(req.URL.Path, routes.ApiArticlePrefix+"/")
	if !ok || slug == "" || strings.Contains(slug, "/") ||
		req.Header.Get("Origin") != "" || req.Header.Get("Sec-Fetch-Site") != "" {
		return false
	}
	if _, err := req.Cookie(sessionCookie); err == nil {
		return false
	}
	_, _, hasBasicAuth := req.BasicAuth()
	return hasBasicAuth
}

// isViteAssetRequest reports whether the request targets the Vite build
// subtree. The static files are public: they load from a secondary host
// without the visitor's session, so neither credentialed CORS nor a CSRF
// cookie belongs on them.
func isViteAssetRequest(ctx context.Context) bool {
	request := anduin.Request(ctx)

	return request != nil && isViteAssetPath(request.URL.Path)
}

// isSafeViteAssetRequest limits the CSRF skip to safe methods. An unsafe request
// to a static path still carries an Origin and stays protected.
func isSafeViteAssetRequest(ctx context.Context) bool {
	request := anduin.Request(ctx)
	if request == nil || !isViteAssetPath(request.URL.Path) {
		return false
	}

	switch request.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
		return true
	default:
		return false
	}
}

func isViteAssetPath(path string) bool {
	return routes.ViteBuild.InSubtree(path)
}

// readiness reports whether the process can serve traffic. Liveness stays
// separate: the database must answer, and the renderer decides whether a
// required SSR sidecar must answer too. The renderer treats a disabled
// renderer-wide default, an explicit CSR fallback, and an unsupported
// transport as not gating readiness, so this type only maps its typed reason.
type readiness struct {
	database storage.Connection
	renderer *inertia.Renderer
}

func newReadiness(db storage.Connection, renderer *inertia.Renderer) readiness {
	return readiness{database: db, renderer: renderer}
}

// readinessError carries a stable, secret-free reason for /api/ready. The
// handler reads the reason through ReadinessReason instead of matching error
// text.
type readinessError struct {
	reason string
}

func (err readinessError) Error() string { return err.reason }

func (err readinessError) ReadinessReason() string { return err.reason }

// Health returns the first reason the process is not ready. The reasons are
// stable and carry no configuration values, so readiness output cannot leak a
// connection string.
func (r readiness) Health(ctx context.Context) error {
	if err := r.database.Health(ctx); err != nil {
		return readinessError{reason: "database_unavailable"}
	}
	if r.renderer == nil {
		return nil
	}
	if err := r.renderer.Health(ctx); err != nil {
		reason := "unavailable"
		var ssrErr *inertia.ReadinessError
		if errors.As(err, &ssrErr) && ssrErr.Status != "" {
			reason = string(ssrErr.Status)
		}

		return readinessError{reason: reason}
	}

	return nil
}

func (a *App) Start() error {
	return a.Server.Start()
}

// Shutdown stops accepting requests and waits for in-flight ones. Close
// releases the dependencies afterwards.
func (a *App) Shutdown(ctx context.Context) error {
	return a.Server.Shutdown(ctx)
}

// Close releases dependencies in reverse construction order.
func (a *App) Close(ctx context.Context) error {
	return a.closers.Close(ctx)
}

func newJar(
	appCfg config.App,
	sessionCfg config.Session,
) (*kiks.Jar, error) {
	keys := kiks.Keys{
		Authentication: sessionCfg.AuthenticationKey,
		Encryption:     sessionCfg.EncryptionKey,
	}
	store, err := kiks.NewCookieStore(keys)
	if err != nil {
		return nil, err
	}

	return kiks.NewJar(keys, store,
		middleware.CookieDefinitions(sessionCfg, appCfg.IsProduction())...,
	)
}

func newTelemetry(
	ctx context.Context,
	appCfg config.App,
	cfg config.Telemetry,
) (*telemetry.Telemetry, error) {
	opts := []telemetry.Option{
		telemetry.WithTraceSampleRate(cfg.TraceSampleRate),
		telemetry.WithBatchConfig(
			cfg.BatchSize,
			time.Duration(cfg.BatchTimeoutMs)*time.Millisecond,
			2048,
		),
		telemetry.WithLogLevel(cfg.LogLevel),
	}
	if !appCfg.IsProduction() {
		opts = append(opts, telemetry.WithConsole())
	}
	headers := telemetry.ParseHeaders(cfg.OtlpHeaders)
	if cfg.OtlpLogsEndpoint != "" {
		opts = append(opts, telemetry.WithOTLPLogs(cfg.OtlpLogsEndpoint, headers))
	}
	if cfg.OtlpTracesEndpoint != "" {
		opts = append(opts, telemetry.WithOTLPTraces(cfg.OtlpTracesEndpoint, headers))
	}
	if cfg.OtlpMetricsEndpoint != "" {
		opts = append(opts, telemetry.WithOTLPMetrics(cfg.OtlpMetricsEndpoint, headers))
	}

	return telemetry.New(ctx, cfg.ServiceName, cfg.ServiceVersion, opts...)
}

func newEmailSenders(
	ctx context.Context,
	cfg config.Mail,
	app config.App,
) (postmand.TransactionalSender, postmand.MarketingSender, error) {
	if err := validateEmailConfig(cfg, app); err != nil {
		return nil, nil, err
	}

	switch cfg.Driver {
	case config.SESDriver:
		client, err := mailclients.NewSES(ctx, cfg)
		if err != nil {
			return nil, nil, fmt.Errorf("create AWS SES sender: %w", err)
		}
		return client, client, nil
	case config.MailpitDriver:
		client, err := postmand.NewMailpit(postmand.MailpitConfig{
			Host: cfg.Host,
			Port: cfg.Port,
		})
		if err != nil {
			return nil, nil, fmt.Errorf("create Mailpit client: %w", err)
		}

		return client, client, nil
	case config.SMTPDriver:
		client, err := postmand.NewSMTP(postmand.SMTPConfig{
			Host:     cfg.SMTPHost,
			Port:     cfg.SMTPPort,
			Username: cfg.SMTPUsername,
			Password: cfg.SMTPPassword,
			TLS:      postmand.SMTPTLSMode(cfg.SMTPTLS),
		})
		if err != nil {
			return nil, nil, fmt.Errorf("create SMTP sender: %w", err)
		}

		return client, client, nil
	case config.LogDriver:
		client := postmand.NewLog(slog.Default())

		return client, client, nil
	default:
		return nil, nil, fmt.Errorf("unsupported email provider %q", cfg.Driver)
	}
}

func validateEmailConfig(cfg config.Mail, app config.App) error {
	switch cfg.Driver {
	case config.MailpitDriver:
		if app.IsProduction() {
			return fmt.Errorf(
				"email provider %q is for local development; set EMAIL_PROVIDER=%s or ses (or %s for a production-like local run) in production",
				config.MailpitDriver,
				config.SMTPDriver,
				config.LogDriver,
			)
		}
	case config.SMTPDriver, config.SESDriver, config.LogDriver:
	default:
		return fmt.Errorf("unsupported email provider %q", cfg.Driver)
	}

	return nil
}

func newCoverStore(ctx context.Context, cfg config.R2) (objectstorage.CoverStore, error) {
	if !cfg.Enabled() {
		return nil, nil
	}
	return objectstorage.NewR2(ctx, cfg)
}

// NewRenderer builds the Inertia renderer cmd/app uses, including the shared
// props and kiks flash providers. Tests use it so their renderer mirrors the
// app wiring instead of duplicating it.
func NewRenderer(cfg config.Config, hosts *routing.Hosts) (*inertia.Renderer, error) {
	return inertia.NewRenderer(
		inertia.RendererConfig{
			ContainerID:         cfg.Inertia.ContainerID,
			BuildPathURL:        routes.ViteBuild.FullURL(hosts),
			EntryPoint:          cfg.Inertia.EntryPoint,
			ViteDevURL:          cfg.Inertia.ViteDevURL,
			SSRURL:              cfg.Inertia.SSRURL,
			SSRTimeout:          cfg.Inertia.SSRRequestTimeout,
			SSRMaxResponseBytes: cfg.Inertia.SSRMaxResponseBytes,
		},
		inertia.WithRoot(resources.Root),
		inertia.WithAssetFS(assets.Files),
		// The root document title is the display name, not the identifier.
		inertia.WithProjectName(cfg.App.SiteName),
		inertia.WithEnvironment(cfg.App.Environment),
		// Production server-renders every page; PageBuilder.CSR() opts a page
		// out. Development keeps the per-page .SSR() opt-in so a bare go run does
		// not depend on the Vite SSR endpoint.
		inertia.WithSSRDefault(cfg.App.IsProduction()),
		inertia.WithProtocolDebug(cfg.Inertia.ProtocolDebug),
		inertia.WithShared(inertia.Props{
			"appVersion": cfg.Version,
			"siteName":   cfg.App.SiteName,
			"hosts":      cfg.App.HostOrigins(),
		}),
		inertia.WithSharedProvider(sharedAuth),
		// Layouts render page.flash from the kiks flash cookie.
		inertia.WithFlashProvider(func(ctx context.Context) any {
			return kiks.Flashes(ctx)
		}),
		// Only production fails a page on an SSR error. Development and tests
		// fall back to client rendering, so go run and the app tests work
		// without the Vite dev server or the cmd/ssr sidecar.
		inertia.WithSSRFailFast(cfg.App.IsProduction() && cfg.Inertia.SSRFailFast),
	)
}

// sharedAuth gives every page the visitor's sign-in state, so layouts can
// switch between "Log in" and "Sign out" without each handler passing it.
func sharedAuth(ctx context.Context) (inertia.Props, error) {
	session, err := kiks.Get[*middleware.Session](ctx)
	if err != nil {
		return nil, err
	}

	return inertia.FromStruct(payloads.AuthPageProps{
		Auth: payloads.AuthState{IsAuthenticated: session != nil && session.IsAuthenticated},
	}), nil
}
