// Package searchbus searches tasks and notes by meaning and answers questions
// about them.
package searchbus

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/casebrophy/planner/business/domain/embeddingbus"
	"github.com/casebrophy/planner/business/sdk/sanitize"
	"github.com/casebrophy/planner/foundation/logger"
)

const (
	// MinSimilarity is the weakest cosine similarity still counted as a match.
	MinSimilarity = 0.4

	maxSources   = 15
	maxKeywords  = 10
	embedTimeout = 20 * time.Second
)

// ErrAnswerUnavailable is returned when there are items but no answer can be
// written, because no model is configured or it failed.
var ErrAnswerUnavailable = errors.New("answering isn't available")

const nothingFound = "I couldn't find anything about that in your tasks or notes."

// Storer finds tasks and notes, best match first.
type Storer interface {
	QueryNearest(ctx context.Context, vec []float32, minSimilarity float64, limit int) ([]Item, error)
	QueryByKeywords(ctx context.Context, words []string, limit int) ([]Item, error)
}

// Answerer has a model answer a prompt.
type Answerer interface {
	Answer(ctx context.Context, prompt string) (Reply, error)
}

type Business struct {
	log        *logger.Logger
	storer     Storer
	embeddings *embeddingbus.Business
	answerer   Answerer
	location   *time.Location
}

// NewBusiness constructs the search business. embeddings may be nil, and search is
// then by keyword only.
func NewBusiness(log *logger.Logger, storer Storer, embeddings *embeddingbus.Business) *Business {
	return &Business{log: log, storer: storer, embeddings: embeddings, location: time.UTC}
}

// WithAnswerer sets what Ask uses. answerer may be nil when no model is
// configured. location is the user's timezone, used for the dates in the prompt.
func (b *Business) WithAnswerer(answerer Answerer, location *time.Location) {
	b.answerer = answerer
	if location != nil {
		b.location = location
	}
}

// Related returns the items nearest in meaning to the query. It returns none,
// without an error, when there is no embedder or it can't be reached.
func (b *Business) Related(ctx context.Context, query string, limit int) ([]Item, error) {
	if b.embeddings == nil || !b.embeddings.Enabled() {
		return nil, nil
	}

	vec, err := b.embed(ctx, query)
	if err != nil {
		b.log.Error(ctx, "searchbus", "msg", "embedding the query failed", "error", err)
		return nil, nil
	}

	items, err := b.storer.QueryNearest(ctx, vec, MinSimilarity, limit)
	if err != nil {
		return nil, fmt.Errorf("query nearest: %w", err)
	}
	return items, nil
}

// Ask answers a question from the user's tasks and notes.
func (b *Business) Ask(ctx context.Context, question string) (Answer, error) {
	items, err := b.retrieve(ctx, question)
	if err != nil {
		return Answer{}, fmt.Errorf("retrieve: %w", err)
	}
	if len(items) == 0 {
		return Answer{Text: nothingFound}, nil
	}

	if b.answerer == nil {
		return Answer{}, ErrAnswerUnavailable
	}

	var masker sanitize.Masker
	prompt, included, err := buildPrompt(&masker, question, items, time.Now(), b.location)
	if err != nil {
		return Answer{}, fmt.Errorf("build prompt: %w", err)
	}

	reply, err := b.answerer.Answer(ctx, prompt)
	if err != nil {
		b.log.Error(ctx, "searchbus", "msg", "answering failed", "error", err)
		return Answer{}, fmt.Errorf("%w: %s", ErrAnswerUnavailable, err)
	}
	if strings.TrimSpace(reply.Answer) == "" {
		return Answer{}, fmt.Errorf("%w: empty answer", ErrAnswerUnavailable)
	}

	return Answer{
		Text:    strings.TrimSpace(masker.Unmask(reply.Answer)),
		Found:   reply.Found,
		Sources: used(included, reply.Used),
	}, nil
}

// retrieve merges matches by meaning with matches by keyword, taking from each in
// turn so that neither crowds out the other.
func (b *Business) retrieve(ctx context.Context, question string) ([]Item, error) {
	nearest, err := b.Related(ctx, question, maxSources)
	if err != nil {
		return nil, err
	}

	var matched []Item
	if words := keywords(question); len(words) > 0 {
		matched, err = b.storer.QueryByKeywords(ctx, words, maxSources)
		if err != nil {
			return nil, fmt.Errorf("query by keywords: %w", err)
		}
	}

	var items []Item
	seen := make(map[uuid.UUID]bool)
	for i := 0; i < max(len(nearest), len(matched)); i++ {
		for _, list := range [][]Item{nearest, matched} {
			if i < len(list) && !seen[list[i].ID] && len(items) < maxSources {
				seen[list[i].ID] = true
				items = append(items, list[i])
			}
		}
	}
	return items, nil
}

func (b *Business) embed(ctx context.Context, query string) ([]float32, error) {
	ctx, cancel := context.WithTimeout(ctx, embedTimeout)
	defer cancel()

	type result struct {
		vec []float32
		err error
	}
	done := make(chan result, 1)

	// The Ollama client only honours the context until a request is queued, so
	// don't rely on it to give up on a server that hangs.
	go func() {
		vec, err := b.embeddings.EmbedQuery(ctx, query)
		done <- result{vec, err}
	}()

	select {
	case r := <-done:
		return r.vec, r.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// used maps the numbers a model returned back to items, ignoring any that are
// repeated or were never in the prompt.
func used(items []Item, numbers []int) []Item {
	var sources []Item
	seen := make(map[int]bool)
	for _, n := range numbers {
		if n < 1 || n > len(items) || seen[n] {
			continue
		}
		seen[n] = true
		sources = append(sources, items[n-1])
	}
	return sources
}
