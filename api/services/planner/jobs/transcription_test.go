package jobs_test

import (
	"context"
	"errors"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/casebrophy/planner/api/services/planner/jobs"
	"github.com/casebrophy/planner/foundation/logger"
)

// mockNextTranscriber has two recordings waiting, then fails once, then has none.
type mockNextTranscriber struct {
	calls atomic.Int32
}

func (m *mockNextTranscriber) TranscribeNext(context.Context) (bool, error) {
	switch m.calls.Add(1) {
	case 1, 2:
		return true, nil
	case 3:
		return false, errors.New("query failed")
	default:
		return false, nil
	}
}

func TestTranscriptionJob_DrainsAndSurvivesErrors(t *testing.T) {
	bus := &mockNextTranscriber{}
	job := jobs.TranscriptionJob{
		Log:      logger.New(os.Stdout, logger.LevelInfo, "test"),
		Bus:      bus,
		Interval: 5 * time.Millisecond,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})
	go func() {
		job.Run(ctx)
		close(done)
	}()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && bus.calls.Load() < 5 {
		time.Sleep(2 * time.Millisecond)
	}
	if got := bus.calls.Load(); got < 5 {
		t.Fatalf("expected the job to keep polling after an error, got %d calls", got)
	}

	cancel()
	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("Run did not return after ctx cancel")
	}
}
