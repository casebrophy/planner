package jobs

import (
	"context"
	"time"

	"github.com/casebrophy/planner/foundation/logger"
)

// NextTranscriber is the subset of recordingbus.Business the job needs.
type NextTranscriber interface {
	TranscribeNext(ctx context.Context) (bool, error)
}

// TranscriptionJob transcribes waiting recordings one at a time. Interval is how long
// it waits when there are none, and defaults to 3 seconds when zero.
type TranscriptionJob struct {
	Log      *logger.Logger
	Bus      NextTranscriber
	Interval time.Duration
}

// Name satisfies Job.
func (TranscriptionJob) Name() string { return "transcription" }

// Run blocks until ctx is cancelled.
func (j TranscriptionJob) Run(ctx context.Context) {
	interval := j.Interval
	if interval == 0 {
		interval = 3 * time.Second
	}

	for {
		more, err := j.Bus.TranscribeNext(ctx)
		if err != nil && ctx.Err() == nil {
			j.Log.Error(ctx, "transcription", "msg", "transcribing failed", "error", err)
		}
		if more && err == nil {
			continue
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}
