// Package claudesuggest reads inbox items with Claude.
package claudesuggest

import (
	"context"
	"fmt"

	"github.com/casebrophy/planner/business/domain/suggestionbus"
	"github.com/casebrophy/planner/foundation/claudecli"
)

const schema = `{
    "type": "object",
    "properties": {
        "items": {
            "type": "array",
            "items": {
                "type": "object",
                "properties": {
                    "kind": {"type": "string", "enum": ["task", "note"]},
                    "title": {"type": "string"},
                    "description": {"type": "string"},
                    "dueDate": {"type": "string"},
                    "content": {"type": "string"},
                    "whole": {"type": "boolean"},
                    "duplicateOf": {"type": "integer"}
                },
                "required": ["kind", "title", "description", "dueDate", "content", "whole", "duplicateOf"]
            }
        }
    },
    "required": ["items"]
}`

// Suggester implements suggestionbus.Suggester.
type Suggester struct {
	client *claudecli.Client
}

// New creates a Suggester.
func New(client *claudecli.Client) *Suggester {
	return &Suggester{client: client}
}

// Suggest sends the prompt, which holds all the data needed, straight to the model.
func (s *Suggester) Suggest(ctx context.Context, prompt string) (suggestionbus.Reply, error) {
	var reply suggestionbus.Reply
	if err := s.client.RunJSON(ctx, prompt, schema, &reply, nil, claudecli.RunOptions{Direct: true}); err != nil {
		return suggestionbus.Reply{}, fmt.Errorf("suggest: %w", err)
	}
	return reply, nil
}
