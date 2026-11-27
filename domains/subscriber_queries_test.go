package domains_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/mbvlabs/andurel/pkg/storage"
	"mortenvistisen/domains"
	"mortenvistisen/migrations"
)

func TestSubscriberQueriesPreserveNullsAndTransactions(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	s := domains.NewSubscribers(db)
	ctx := t.Context()
	entity := domains.Subscriber{
		Email:        sql.NullString{String: "reader@example.com", Valid: true},
		SubscribedAt: sql.NullTime{Time: time.Now(), Valid: true},
	}
	saved, err := s.Save(ctx, entity)
	if err != nil {
		t.Fatal(err)
	}
	found, err := s.Find(ctx, saved.ID)
	if err != nil || found.Referer.Valid || found.IsVerified.Valid {
		t.Fatalf("nullable values: %+v, %v", found, err)
	}
	found.Referer = sql.NullString{String: "source", Valid: true}
	found, err = s.Save(ctx, found)
	if err != nil || found.Referer.String != "source" || found.IsVerified.Valid {
		t.Fatalf("update: %+v, %v", found, err)
	}

	rollback := errors.New("rollback")
	err = storage.AtomicOps(ctx, storage.NewTransactor(db), func(ctx context.Context, tx storage.Tx) error {
		locked, err := s.InTx(tx).FindForUpdate(ctx, saved.ID)
		if err != nil {
			return err
		}
		locked.IsVerified = sql.NullBool{Bool: true, Valid: true}
		if _, err := s.InTx(tx).Save(ctx, locked); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("transaction: %v", err)
	}
	found, err = s.Find(ctx, saved.ID)
	if err != nil || found.IsVerified.Valid {
		t.Fatalf("rollback: %+v, %v", found, err)
	}
	page, err := s.Paginate(ctx, 2, 10)
	if err != nil || page.TotalCount != 1 {
		t.Fatalf("pagination: %+v, %v", page, err)
	}
	deleted, err := s.Destroy(ctx, []int32{saved.ID, saved.ID + 1})
	if err != nil || deleted != 1 {
		t.Fatalf("delete: %d, %v", deleted, err)
	}
	if _, err := s.Find(ctx, saved.ID); !errors.Is(err, domains.ErrNotFound) {
		t.Fatalf("find deleted: %v", err)
	}
}
