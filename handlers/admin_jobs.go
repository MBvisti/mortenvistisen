package handlers

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"mortenvistisen/domains"
	"mortenvistisen/payloads"
	"mortenvistisen/routes"

	"github.com/mbvlabs/andurel/pkg/anduin"
	"github.com/mbvlabs/andurel/pkg/inertia"
	"github.com/mbvlabs/andurel/pkg/kiks"
	"github.com/riverqueue/river/rivertype"
)

type AdminJobsHandler struct {
	jobs     domains.Jobs
	renderer *inertia.Renderer
}

func NewAdminJobsHandler(jobs domains.Jobs, renderer *inertia.Renderer) AdminJobsHandler {
	return AdminJobsHandler{jobs, renderer}
}

func (h AdminJobsHandler) Register(rt *anduin.Router, middleware ...anduin.Middleware) {
	rt.Route(routes.AdminJobIndex).Get(h.Index, middleware...)
	rt.Route(routes.AdminJobShow).Get(h.Show, middleware...)
	rt.Route(routes.AdminJobRun).Post(h.Run, middleware...)
	rt.Route(routes.AdminJobRetry).Post(h.Retry, middleware...)
	rt.Route(routes.AdminJobCancel).Post(h.Cancel, middleware...)
	rt.Route(routes.AdminJobDestroy).Delete(h.Destroy, middleware...)
}

func newJobData(job *rivertype.JobRow) payloads.AdminJob {
	data := payloads.AdminJob{ID: job.ID, State: string(job.State), Attempt: job.Attempt, MaxAttempts: job.MaxAttempts,
		AttemptedAt: job.AttemptedAt, AttemptedBy: job.AttemptedBy, CreatedAt: job.CreatedAt,
		FinalizedAt: job.FinalizedAt, ScheduledAt: job.ScheduledAt, Priority: job.Priority,
		Args: json.RawMessage(job.EncodedArgs), Errors: make([]payloads.AdminJobAttemptError, 0, len(job.Errors)), Kind: job.Kind,
		Metadata: json.RawMessage(job.Metadata), Queue: job.Queue, Tags: job.Tags,
		UniqueKey: hex.EncodeToString(job.UniqueKey), UniqueStates: make([]string, 0, len(job.UniqueStates)),
		CanDelete: job.State != rivertype.JobStateRunning}
	for _, entry := range job.Errors {
		data.Errors = append(data.Errors, payloads.AdminJobAttemptError{At: entry.At, Attempt: entry.Attempt, Error: entry.Error, Trace: entry.Trace})
	}
	for _, state := range job.UniqueStates {
		data.UniqueStates = append(data.UniqueStates, string(state))
	}
	if data.AttemptedBy == nil {
		data.AttemptedBy = []string{}
	}
	if data.Tags == nil {
		data.Tags = []string{}
	}
	switch job.State {
	case rivertype.JobStateScheduled, rivertype.JobStateRetryable, rivertype.JobStatePending:
		data.CanRun = true
	case rivertype.JobStateCancelled, rivertype.JobStateCompleted, rivertype.JobStateDiscarded:
		data.CanRestart = true
	}
	switch job.State {
	case rivertype.JobStateAvailable, rivertype.JobStatePending, rivertype.JobStateRetryable, rivertype.JobStateRunning, rivertype.JobStateScheduled:
		data.CanCancel = true
	}
	return data
}

func (h AdminJobsHandler) Index(ctx context.Context) error {
	query := anduin.Request(ctx).URL.Query()
	page, _ := strconv.ParseInt(query.Get("page"), 10, 64)
	filter := domains.JobFilter{Search: strings.TrimSpace(query.Get("search"))}
	for _, state := range rivertype.JobStates() {
		if query.Get("state") == string(state) {
			filter.State = string(state)
			break
		}
	}
	list, err := h.jobs.Paginate(ctx, filter, page, 25)
	if err != nil {
		return err
	}
	stats, err := h.jobs.Stats(ctx)
	if err != nil {
		return err
	}
	items := make([]payloads.AdminJobSummary, 0, len(list.Jobs))
	for _, job := range list.Jobs {
		item := payloads.AdminJobSummary{ID: job.ID, State: job.State, Attempt: job.Attempt, MaxAttempts: job.MaxAttempts, CreatedAt: job.CreatedAt, ScheduledAt: job.ScheduledAt, Priority: job.Priority, Kind: job.Kind, Queue: job.Queue}
		if job.AttemptedAt.Valid {
			item.AttemptedAt = &job.AttemptedAt.Time
		}
		if job.FinalizedAt.Valid {
			item.FinalizedAt = &job.FinalizedAt.Time
		}
		items = append(items, item)
	}
	byState := make(map[string]any, len(stats.ByState))
	for state, count := range stats.ByState {
		byState[state] = count
	}
	return h.renderer.Page(ctx, "Admin/Job/Index", inertia.FromStruct(payloads.AdminJobIndexPageProps{
		Items: items, Pagination: payloads.OperationsPagination{Page: list.Page, PageSize: list.PageSize, TotalCount: list.TotalCount, TotalPages: list.TotalPages},
		Filters: payloads.AdminJobFilters{State: filter.State, Search: filter.Search},
		Stats:   payloads.AdminJobStats{Total: stats.Total, ByState: byState},
	})).Render()
}

func jobID(ctx context.Context) (int64, error) {
	id, err := strconv.ParseInt(anduin.PathValue(ctx, "id"), 10, 64)
	if err != nil {
		return 0, anduin.BadRequest(err)
	}
	return id, nil
}

func (h AdminJobsHandler) Show(ctx context.Context) error {
	id, err := jobID(ctx)
	if err != nil {
		return err
	}
	job, err := h.jobs.Get(ctx, id)
	if errors.Is(err, rivertype.ErrNotFound) {
		return domains.ErrNotFound
	}
	if err != nil {
		return err
	}
	return h.renderer.Page(ctx, "Admin/Job/Show", inertia.FromStruct(payloads.AdminJobShowPageProps{Item: newJobData(job)})).Render()
}

func (h AdminJobsHandler) action(ctx context.Context, action string) error {
	id, err := jobID(ctx)
	if err != nil {
		return err
	}
	var message string
	switch action {
	case "run":
		_, err = h.jobs.Retry(ctx, id)
		message = "Job made available to run now"
	case "restart":
		_, err = h.jobs.Retry(ctx, id)
		message = "Job restarted and made available"
	case "cancel":
		_, err = h.jobs.Cancel(ctx, id)
		message = "Job cancellation requested"
	case "delete":
		_, err = h.jobs.Delete(ctx, id)
		message = "Job permanently deleted"
	}
	target := routes.AdminJobShow.URL(id)
	kind := kiks.FlashSuccess
	if err != nil {
		kind = kiks.FlashError
		message = fmt.Sprintf("Could not %s job: %v", action, err)
	} else if action == "delete" {
		target = routes.AdminJobIndex.URL()
	}
	if err := kiks.AddFlash(ctx, kind, message); err != nil {
		return err
	}
	return h.renderer.Redirect(ctx, target, http.StatusSeeOther)
}
func (h AdminJobsHandler) Run(ctx context.Context) error     { return h.action(ctx, "run") }
func (h AdminJobsHandler) Retry(ctx context.Context) error   { return h.action(ctx, "restart") }
func (h AdminJobsHandler) Cancel(ctx context.Context) error  { return h.action(ctx, "cancel") }
func (h AdminJobsHandler) Destroy(ctx context.Context) error { return h.action(ctx, "delete") }
