package jobs

import (
	"context"
	"time"

	"github.com/casebrophy/planner/foundation/logger"
)

// NextIndexer is the subset of embeddingbus.Business the job needs.
type NextIndexer interface {
	IndexNext(ctx context.Context) (bool, error)
}

// IndexJob embeds new and changed tasks and notes one at a time, for searching by
// meaning. Interval is how long it waits when there are none, and defaults to 10
// seconds when zero. Each error in a row doubles the wait, up to MaxBackoff, which
// defaults to 5 minutes.
type IndexJob struct {
	Log        *logger.Logger
	Bus        NextIndexer
	Interval   time.Duration
	MaxBackoff time.Duration
}

// Name satisfies Job.
func (IndexJob) Name() string { return "index" }

// Run blocks until ctx is cancelled.
func (j IndexJob) Run(ctx context.Context) {
	interval := j.Interval
	if interval == 0 {
		interval = 10 * time.Second
	}
	maxBackoff := j.MaxBackoff
	if maxBackoff == 0 {
		maxBackoff = 5 * time.Minute
	}

	backoff := interval
	for {
		more, err := j.Bus.IndexNext(ctx)
		wait := interval
		switch {
		case err != nil:
			if ctx.Err() == nil {
				j.Log.Error(ctx, "index", "msg", "indexing failed", "error", err, "retry_in", backoff)
			}
			wait = backoff
			backoff = min(backoff*2, maxBackoff)
		case more:
			backoff = interval
			wait = 0
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}
