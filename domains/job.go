package domains

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"mortenvistisen/domains/internal/queries"

	"github.com/mbvlabs/andurel/pkg/storage"
	"github.com/riverqueue/river/rivertype"
)

type JobSummary struct {
	ID          int64        `andurel:"id"`
	State       string       `andurel:"state"`
	Attempt     int16        `andurel:"attempt"`
	MaxAttempts int16        `andurel:"max_attempts"`
	AttemptedAt sql.NullTime `andurel:"attempted_at"`
	FinalizedAt sql.NullTime `andurel:"finalized_at"`
	CreatedAt   time.Time    `andurel:"created_at"`
	ScheduledAt time.Time    `andurel:"scheduled_at"`
	Priority    int16        `andurel:"priority"`
	Kind        string       `andurel:"kind"`
	Queue       string       `andurel:"queue"`
}

type JobFilter struct{ State, Search string }
type PaginatedJobs struct {
	Jobs                                   []JobSummary
	TotalCount, Page, PageSize, TotalPages int64
}
type JobStats struct {
	Total   int64
	ByState map[string]int64
}

type Jobs struct {
	queries *queries.Queries
	client  jobClient
}

type jobClient interface {
	JobGet(context.Context, int64) (*rivertype.JobRow, error)
	JobRetry(context.Context, int64) (*rivertype.JobRow, error)
	JobCancel(context.Context, int64) (*rivertype.JobRow, error)
	JobDelete(context.Context, int64) (*rivertype.JobRow, error)
}

func NewJobs(db storage.Connection, queue *storage.QueueInsert) Jobs {
	return Jobs{queries: queries.New(db), client: queue.Client()}
}
func (j Jobs) Get(ctx context.Context, id int64) (*rivertype.JobRow, error) {
	return j.client.JobGet(ctx, id)
}
func (j Jobs) Retry(ctx context.Context, id int64) (*rivertype.JobRow, error) {
	return j.client.JobRetry(ctx, id)
}
func (j Jobs) Cancel(ctx context.Context, id int64) (*rivertype.JobRow, error) {
	return j.client.JobCancel(ctx, id)
}
func (j Jobs) Delete(ctx context.Context, id int64) (*rivertype.JobRow, error) {
	return j.client.JobDelete(ctx, id)
}

func (j Jobs) Paginate(ctx context.Context, filter JobFilter, page, size int64) (PaginatedJobs, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 25
	}
	if size > 100 {
		size = 100
	}
	search := strings.TrimSpace(filter.Search)
	count, err := j.queries.CountJobs(ctx, queries.CountJobsParams{Column1: filter.State, Column2: search})
	if err != nil {
		return PaginatedJobs{}, err
	}
	items, err := j.queries.ListJobs[JobSummary](ctx, queries.ListJobsParams{
		Column1: filter.State,
		Column2: search,
		Column3: size,
		Column4: (page - 1) * size,
	})
	if err != nil {
		return PaginatedJobs{}, err
	}
	if items == nil {
		items = []JobSummary{}
	}
	return PaginatedJobs{items, count, page, size, (count + size - 1) / size}, nil
}

func (j Jobs) Stats(ctx context.Context) (JobStats, error) {
	stats := JobStats{ByState: make(map[string]int64)}
	for _, state := range rivertype.JobStates() {
		stats.ByState[string(state)] = 0
	}
	counts, err := j.queries.CountJobsByState[queries.CountJobsByStateRow](ctx)
	if err != nil {
		return JobStats{}, err
	}
	for _, row := range counts {
		stats.ByState[row.State] = row.Count
		stats.Total += row.Count
	}
	return stats, nil
}
