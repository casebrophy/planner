// Package claudeanswer answers search questions with Claude.
package claudeanswer

import (
	"context"
	"fmt"

	"github.com/casebrophy/planner/business/domain/searchbus"
	"github.com/casebrophy/planner/foundation/claudecli"
)

const schema = `{
    "type": "object",
    "properties": {
        "answer": {"type": "string"},
        "found": {"type": "boolean"},
        "used": {"type": "array", "items": {"type": "integer"}}
    },
    "required": ["answer", "found", "used"]
}`

// Answerer implements searchbus.Answerer.
type Answerer struct {
	client *claudecli.Client
}

// New creates an Answerer.
func New(client *claudecli.Client) *Answerer {
	return &Answerer{client: client}
}

// Answer sends the prompt, which holds all the data needed, straight to the model.
func (a *Answerer) Answer(ctx context.Context, prompt string) (searchbus.Reply, error) {
	var reply searchbus.Reply
	shouldEscalate := func() bool {
		return reply.Answer == ""
	}

	if err := a.client.RunJSON(ctx, prompt, schema, &reply, shouldEscalate, claudecli.RunOptions{Direct: true}); err != nil {
		return searchbus.Reply{}, fmt.Errorf("answer: %w", err)
	}

	return reply, nil
}
