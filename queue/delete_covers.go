package queue

import (
	"context"
	"errors"

	"mortenvistisen/queue/jobs"

	"github.com/riverqueue/river"
)

type CoverDeleter interface {
	Delete(context.Context, string) error
}

type deleteCoverWorker[T river.JobArgs] struct {
	river.WorkerDefaults[T]
	store CoverDeleter
	key   func(T) string
}

func (w deleteCoverWorker[T]) Work(ctx context.Context, job *river.Job[T]) error {
	if w.store == nil {
		return errors.New("R2 is not configured; cannot delete cover")
	}
	return w.store.Delete(ctx, w.key(job.Args))
}

func AddCoverWorkers(workers *river.Workers, store CoverDeleter) {
	river.AddWorker(workers, deleteCoverWorker[jobs.DeleteArticleCoverArgs]{store: store, key: func(args jobs.DeleteArticleCoverArgs) string { return args.Key }})
	river.AddWorker(workers, deleteCoverWorker[jobs.DeleteNewsletterCoverArgs]{store: store, key: func(args jobs.DeleteNewsletterCoverArgs) string { return args.Key }})
	river.AddWorker(workers, deleteCoverWorker[jobs.DeleteProjectCoverArgs]{store: store, key: func(args jobs.DeleteProjectCoverArgs) string { return args.Key }})
}
