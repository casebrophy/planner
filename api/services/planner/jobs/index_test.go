package jobs_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/casebrophy/planner/api/services/planner/jobs"
	"github.com/casebrophy/planner/foundation/logger"
)

// mockNextIndexer always fails, and notes when it was called.
type mockNextIndexer struct {
	calls chan time.Time
}

func (m *mockNextIndexer) IndexNext(context.Context) (bool, error) {
	m.calls <- time.Now()
	return false, errors.New("embedder down")
}

func TestIndexJob_BacksOffOnErrors(t *testing.T) {
	bus := &mockNextIndexer{calls: make(chan time.Time, 100)}
	job := jobs.IndexJob{
		Log:      logger.New(os.Stdout, logger.LevelInfo, "test"),
		Bus:      bus,
		Interval: 10 * time.Millisecond,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})
	go func() {
		job.Run(ctx)
		close(done)
	}()

	var times []time.Time
	for len(times) < 5 {
		select {
		case at := <-bus.calls:
			times = append(times, at)
		case <-time.After(2 * time.Second):
			t.Fatal("expected the job to keep trying after errors")
		}
	}

	// The waits are 10, 20, 40 and 80ms.
	if got := times[4].Sub(times[0]); got < 150*time.Millisecond {
		t.Fatalf("expected the waits to grow, five calls took %s", got)
	}

	cancel()
	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("Run did not return after ctx cancel")
	}
}
