package domains_test

import (
	"encoding/base64"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"uuid"

	"mortenvistisen/migrations"

	"github.com/mbvlabs/andurel/pkg/auth"
	"github.com/mbvlabs/andurel/pkg/storage"
	"golang.org/x/crypto/argon2"
)

func TestUpgradeOriginalDatabase(t *testing.T) {
	original := fstest.MapFS{}
	files, err := fs.Glob(migrations.Migrations, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if name[:5] > "00022" {
			continue
		}
		data, err := fs.ReadFile(migrations.Migrations, name)
		if err != nil {
			t.Fatal(err)
		}
		original[name] = &fstest.MapFile{Data: data}
	}
	if len(original) != 22 {
		t.Fatalf("expected 22 original migrations, got %d", len(original))
	}

	db, _ := testCluster.NewTestDBWithConfig(t, original, ".")
	ctx := t.Context()
	userID := uuid.New()
	// The original app used base64(hash):base64(salt) with these Argon2id
	// parameters; migration must retain both the bytes and log-in compatibility.
	password, pepper := "upgrade-test-password", "upgrade-test-pepper"
	salt := []byte("test-legacy-salt")
	hash := argon2.IDKey([]byte(password+pepper), salt, 2, 19*1024, 1, 32)
	legacyHash := base64.RawStdEncoding.EncodeToString(hash) + ":" + base64.RawStdEncoding.EncodeToString(salt)
	for _, seed := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO users(id, created_at, updated_at, email, password, is_admin) VALUES ($1, now(), now(), 'admin@example.com', $2, true)`, []any{userID, []byte(legacyHash)}},
		{`INSERT INTO tokens(id, created_at, updated_at, scope, expires_at, hash, meta_data)
			VALUES ($1, now(), now(), 'user_password_reset', now() + interval '1 hour', 'existing-reset', '{"email":"admin@example.com"}'),
				($2, now(), now(), 'subscriber_email_verification', now() + interval '1 hour', 'existing-subscription', '{"subscriber_id":1}')`, []any{uuid.New(), uuid.New()}},
		{`INSERT INTO articles(created_at, updated_at, title, slug) VALUES (now(), now(), 'Original post', 'original-post')`, nil},
		{`INSERT INTO river_job(kind, max_attempts, args) VALUES ('delete_article_cover', 10, '{"article_id":1,"key":"covers/old.png"}')`, nil},
	} {
		if _, err := db.Exec(ctx, seed.sql, seed.args...); err != nil {
			t.Fatalf("seed original data: %v", err)
		}
	}

	for range 2 { // The second invocation must be a no-op.
		if err := storage.RunMigrations(ctx, db, migrations.Migrations, "."); err != nil {
			t.Fatalf("upgrade original database: %v", err)
		}
	}
	var version int
	var oldHash []byte
	var admin bool
	if err := db.QueryRow(ctx, `SELECT session_version, password, is_admin FROM users WHERE id = $1`, userID).
		Scan(&version, &oldHash, &admin); err != nil || version != 1 || string(oldHash) != legacyHash || !admin {
		t.Fatalf("original admin was not preserved: version=%d admin=%t err=%v", version, admin, err)
	}
	if ok, rehash, err := auth.VerifyPasswordAny(string(oldHash), password, pepper); err != nil || !ok || !rehash {
		t.Fatalf("legacy password verification: matched=%t rehash=%t err=%v", ok, rehash, err)
	}
	var owner uuid.UUID
	if err := db.QueryRow(ctx, `SELECT user_id FROM tokens WHERE hash = 'existing-reset'`).Scan(&owner); err != nil || owner != userID {
		t.Fatalf("original reset token owner = %v, err=%v", owner, err)
	}
	var ownerless bool
	if err := db.QueryRow(ctx, `SELECT user_id IS NULL FROM tokens WHERE hash = 'existing-subscription'`).Scan(&ownerless); err != nil || !ownerless {
		t.Fatalf("subscriber token was not preserved: ownerless=%t err=%v", ownerless, err)
	}
	var title, key string
	if err := db.QueryRow(ctx, `SELECT title, (SELECT args->>'key' FROM river_job) FROM articles WHERE slug = 'original-post'`).Scan(&title, &key); err != nil ||
		title != "Original post" || !strings.HasSuffix(key, "/old.png") {
		t.Fatalf("original post and pending job were not preserved: title=%q key=%q err=%v", title, key, err)
	}
	var notificationTable bool
	if err := db.QueryRow(ctx, `SELECT to_regclass('river_notification') IS NOT NULL`).Scan(&notificationTable); err != nil || !notificationTable {
		t.Fatalf("River notification table not installed: %v", err)
	}
}
