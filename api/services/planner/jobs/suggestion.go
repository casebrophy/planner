package jobs

import (
	"context"
	"time"

	"github.com/casebrophy/planner/foundation/logger"
)

// NextSuggester is the subset of suggestionbus.Business the job needs.
type NextSuggester interface {
	SuggestNext(ctx context.Context) (bool, error)
}

// SuggestionJob reads new inbox items one at a time. Interval is how long it waits when
// there are none, and defaults to 3 seconds when zero. After an error it waits ten times
// as long, so a sidecar that is down isn't asked about every item at once.
type SuggestionJob struct {
	Log      *logger.Logger
	Bus      NextSuggester
	Interval time.Duration
}

// Name satisfies Job.
func (SuggestionJob) Name() string { return "suggestion" }

// Run blocks until ctx is cancelled.
func (j SuggestionJob) Run(ctx context.Context) {
	interval := j.Interval
	if interval == 0 {
		interval = 3 * time.Second
	}

	for {
		wait := interval
		more, err := j.Bus.SuggestNext(ctx)
		if err != nil && ctx.Err() == nil {
			j.Log.Error(ctx, "suggestion", "msg", "reading an inbox item failed", "error", err)
			wait = 10 * interval
		}
		if more {
			continue
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}
