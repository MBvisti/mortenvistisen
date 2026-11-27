package main

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"mortenvistisen/domains"
	"mortenvistisen/migrations"

	"github.com/mbvlabs/andurel/pkg/storage/storagetest"
)

func TestFlyReleaseRequiresMigrationURL(t *testing.T) {
	t.Setenv("RELEASE_COMMAND", "1")
	t.Setenv("DATABASE_MIGRATION_URL", "")
	t.Setenv("DB_KIND", "invalid")

	_, err := openMigrationDatabase(t.Context())
	if err == nil || err.Error() != "DATABASE_MIGRATION_URL is required for the Fly release command" {
		t.Fatal("the release must reject a missing migration URL before consulting DB_*")
	}
}

func TestInvalidMigrationURLDoesNotLeakCredentials(t *testing.T) {
	const password = "synthetic-migration-password"
	t.Setenv("DATABASE_MIGRATION_URL", "postgres://user:"+password+"@localhost:invalid/db")

	_, err := openMigrationDatabase(t.Context())
	if err == nil || !strings.Contains(err.Error(), "DATABASE_MIGRATION_URL") ||
		strings.Contains(err.Error(), password) {
		t.Fatal("expected a migration URL error without credentials")
	}
}

func TestFlyReleaseMigratesLegacyDatabaseUsingURL(t *testing.T) {
	cluster, err := storagetest.NewCluster(t.Context())
	if err != nil {
		t.Skipf("start disposable PostgreSQL: %v", err)
	}
	t.Cleanup(func() {
		if err := cluster.Close(context.Background()); err != nil {
			t.Errorf("close disposable PostgreSQL: %v", err)
		}
	})

	legacy := fstest.MapFS{}
	files, err := fs.Glob(migrations.Migrations, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if name >= "00023_" {
			continue
		}
		data, err := fs.ReadFile(migrations.Migrations, name)
		if err != nil {
			t.Fatal(err)
		}
		legacy[name] = &fstest.MapFile{Data: data}
	}
	db, cfg := cluster.NewTestDBWithConfig(t, legacy, ".")
	migrationURL, err := cfg.DatabaseURL()
	if err != nil {
		t.Fatal("build disposable PostgreSQL URL")
	}
	t.Setenv("DATABASE_MIGRATION_URL", migrationURL)
	t.Setenv("RELEASE_COMMAND", "1")
	t.Setenv("DB_KIND", "invalid")

	users := domains.NewUsers(db)
	const email = "release-test@example.com"
	if _, err := users.FindByEmail(t.Context(), email); err == nil || errors.Is(err, domains.ErrNotFound) {
		t.Fatal("legacy database unexpectedly supports the V2 users query")
	}
	for range 2 { // Rerunning the release command must be safe.
		if err := run(); err != nil {
			t.Fatalf("run release migration: %v", err)
		}
	}
	if _, err := users.FindByEmail(t.Context(), email); !errors.Is(err, domains.ErrNotFound) {
		t.Fatalf("query V2 users after migration: %v", err)
	}
}
