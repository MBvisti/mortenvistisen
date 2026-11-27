package domains_test

import (
	"testing"
	"time"

	"mortenvistisen/domains"
	"mortenvistisen/migrations"

	"github.com/mbvlabs/andurel/pkg/storage"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
)

type exampleJobArgs struct{}

func (exampleJobArgs) Kind() string { return "example" }

func TestJobsReadAndAdminActions(t *testing.T) {
	db := testCluster.NewTestDB(t, migrations.Migrations, ".")
	queue, err := storage.NewQueueInsert(db, storage.DefaultQueueConfig())
	if err != nil {
		t.Fatal(err)
	}
	jobs := domains.NewJobs(db, queue)
	empty, err := jobs.Paginate(t.Context(), domains.JobFilter{}, 1, 25)
	if err != nil || empty.TotalCount != 0 || empty.Jobs == nil || len(empty.Jobs) != 0 {
		t.Fatalf("empty list: %+v %v", empty, err)
	}
	inserted, err := queue.Insert(t.Context(), exampleJobArgs{}, &river.InsertOpts{Queue: "custom", ScheduledAt: time.Now().Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	id := inserted.Job.ID
	list, err := jobs.Paginate(t.Context(), domains.JobFilter{State: "scheduled", Search: "EXAMP"}, 1, 25)
	if err != nil {
		t.Fatal(err)
	}
	if list.TotalCount != 1 || len(list.Jobs) != 1 || list.Jobs[0].ID != id ||
		list.Jobs[0].AttemptedAt.Valid || list.Jobs[0].FinalizedAt.Valid {
		t.Fatalf("unexpected list: %+v", list)
	}
	stats, err := jobs.Stats(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Total != 1 || stats.ByState["scheduled"] != 1 || stats.ByState["running"] != 0 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	job, err := jobs.Retry(t.Context(), id)
	if err != nil || job.State != rivertype.JobStateAvailable {
		t.Fatalf("retry: %+v %v", job, err)
	}
	job, err = jobs.Cancel(t.Context(), id)
	if err != nil || job.State != rivertype.JobStateCancelled {
		t.Fatalf("cancel: %+v %v", job, err)
	}
	job, err = jobs.Get(t.Context(), id)
	if err != nil || job.State != rivertype.JobStateCancelled {
		t.Fatalf("get: %+v %v", job, err)
	}
	if _, err = jobs.Delete(t.Context(), id); err != nil {
		t.Fatal(err)
	}
	if _, err = jobs.Get(t.Context(), id); err == nil {
		t.Fatal("deleted job still exists")
	}
}
