// Package suggestionbus reads inbox items and suggests the tasks and notes in them.
package suggestionbus

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/casebrophy/planner/business/sdk/sanitize"
	"github.com/casebrophy/planner/business/sdk/sqldb"
	"github.com/casebrophy/planner/business/types/suggestionstatus"
	"github.com/casebrophy/planner/foundation/logger"
)

const (
	maxAttempts  = 10
	maxOpenTasks = 150
	maxItems     = 20
)

type Storer interface {
	Save(ctx context.Context, sg Suggestion) error
	Delete(ctx context.Context, rawInputID uuid.UUID) error
	QueryByRawInputIDs(ctx context.Context, ids []uuid.UUID) ([]Suggestion, error)
	QueryNextUnread(ctx context.Context) (Capture, error)
	QueryOpenTasks(ctx context.Context, limit int) ([]TaskRef, error)
	QueryFiled(ctx context.Context, rawInputID uuid.UUID) ([]string, error)
}

// Suggester has a model read a prompt.
type Suggester interface {
	Suggest(ctx context.Context, prompt string) (Reply, error)
}

type Business struct {
	log       *logger.Logger
	storer    Storer
	suggester Suggester
	location  *time.Location
}

// NewBusiness constructs the suggestion business. location is the user's timezone,
// which decides what "tomorrow" means.
func NewBusiness(log *logger.Logger, storer Storer, suggester Suggester, location *time.Location) *Business {
	return &Business{log: log, storer: storer, suggester: suggester, location: location}
}

func (b *Business) QueryByRawInputIDs(ctx context.Context, ids []uuid.UUID) ([]Suggestion, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	sgs, err := b.storer.QueryByRawInputIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("query by raw input ids: %w", err)
	}
	return sgs, nil
}

// Reset forgets the suggestion for an item, so it is read again.
func (b *Business) Reset(ctx context.Context, rawInputID uuid.UUID) error {
	if err := b.storer.Delete(ctx, rawInputID); err != nil {
		return fmt.Errorf("reset[%s]: %w", rawInputID, err)
	}
	return nil
}

// SuggestNext reads the newest inbox item that has no suggestion for its current text.
// It returns false when there is none. A failed read is returned as an error after the
// next try has been scheduled.
func (b *Business) SuggestNext(ctx context.Context) (bool, error) {
	capture, err := b.storer.QueryNextUnread(ctx)
	if err != nil {
		if errors.Is(err, sqldb.ErrDBNotFound) {
			return false, nil
		}
		return false, fmt.Errorf("query next unread: %w", err)
	}

	items, err := b.read(ctx, capture)
	if err != nil {
		// Being shut down is not the item's fault.
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		if err := b.fail(ctx, capture); err != nil {
			return false, fmt.Errorf("fail[%s]: %w", capture.RawInputID, err)
		}
		return false, fmt.Errorf("read[%s]: %w", capture.RawInputID, err)
	}

	sg := newSuggestion(capture, suggestionstatus.Done)
	sg.Items = items
	if err := b.storer.Save(ctx, sg); err != nil {
		return false, fmt.Errorf("save[%s]: %w", capture.RawInputID, err)
	}
	return true, nil
}

func (b *Business) read(ctx context.Context, capture Capture) ([]Item, error) {
	tasks, err := b.storer.QueryOpenTasks(ctx, maxOpenTasks)
	if err != nil {
		return nil, fmt.Errorf("query open tasks: %w", err)
	}

	filed, err := b.storer.QueryFiled(ctx, capture.RawInputID)
	if err != nil {
		return nil, fmt.Errorf("query filed: %w", err)
	}

	var masker sanitize.Masker
	prompt, err := buildPrompt(&masker, capture, tasks, filed, b.location)
	if err != nil {
		return nil, fmt.Errorf("build prompt: %w", err)
	}

	reply, err := b.suggester.Suggest(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("suggest: %w", err)
	}

	return toItems(&masker, reply, capture, tasks, b.location), nil
}

func (b *Business) fail(ctx context.Context, capture Capture) error {
	sg := newSuggestion(capture, suggestionstatus.Pending)
	sg.Attempts = capture.Attempts + 1

	if sg.Attempts >= maxAttempts {
		sg.Status = suggestionstatus.Failed
	} else {
		next := time.Now().Add(ComputeBackoff(sg.Attempts))
		sg.NextAttemptAt = &next
	}
	return b.storer.Save(ctx, sg)
}

func newSuggestion(capture Capture, status suggestionstatus.Status) Suggestion {
	now := time.Now()
	return Suggestion{
		RawInputID: capture.RawInputID,
		Status:     status,
		SourceText: capture.Text,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

// toItems keeps what is usable in a reply. A model can leave out a title, invent a date
// or point to a task that isn't there.
func toItems(masker *sanitize.Masker, reply Reply, capture Capture, tasks []TaskRef, location *time.Location) []Item {
	clean := func(s string) string {
		return strings.TrimSpace(masker.Unmask(s))
	}

	var items []Item
	for _, ri := range reply.Items {
		if len(items) == maxItems {
			break
		}

		switch ri.Kind {
		case KindTask:
			item := Item{
				Kind:        KindTask,
				Title:       clean(ri.Title),
				Description: clean(ri.Description),
			}
			if item.Title == "" {
				continue
			}
			if due, err := time.ParseInLocation(time.DateOnly, ri.DueDate, location); err == nil {
				item.DueDate = &due
			}
			if n := ri.DuplicateOf; n >= 1 && n <= len(tasks) {
				item.DuplicateOf = &tasks[n-1]
			}
			items = append(items, item)

		case KindNote:
			item := Item{Kind: KindNote, Content: clean(ri.Content)}
			if ri.Whole {
				item.Content = strings.TrimSpace(capture.Text)
			}
			if item.Content == "" {
				continue
			}
			items = append(items, item)
		}
	}
	return items
}

// ComputeBackoff returns the wait before the next attempt: 1m, 4m, 16m, then every
// hour. With maxAttempts it lasts through a night without the sidecar.
func ComputeBackoff(attempts int) time.Duration {
	const maxBackoff = time.Hour
	d := 15 * time.Second * time.Duration(math.Pow(4, float64(attempts)))
	return min(d, maxBackoff)
}
