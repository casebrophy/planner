package searchapp

import (
	"encoding/json"
	"strings"

	"github.com/casebrophy/planner/business/domain/searchbus"
)

const (
	titleRunes   = 80
	snippetRunes = 200
)

// Item is a task or note found by a search.
type Item struct {
	Kind       string  `json:"kind"`
	ID         string  `json:"id"`
	Title      string  `json:"title"`
	Snippet    string  `json:"snippet"`
	Archived   bool    `json:"archived"`
	Similarity float64 `json:"similarity"`
}

// Related is the response for a search by meaning.
type Related struct {
	Items []Item `json:"items"`
}

func (r Related) Encode() ([]byte, string, error) {
	data, err := json.Marshal(r)
	return data, "application/json", err
}

// Question is the request to ask about tasks and notes.
type Question struct {
	Question string `json:"question"`
}

// Answer is the reply to a question.
type Answer struct {
	Answer  string `json:"answer"`
	Found   bool   `json:"found"`
	Sources []Item `json:"sources"`
}

func (a Answer) Encode() ([]byte, string, error) {
	data, err := json.Marshal(a)
	return data, "application/json", err
}

func toAppItem(item searchbus.Item) Item {
	title := item.Title
	// A note is known by its first line.
	if item.Kind == searchbus.KindNote {
		first, _, _ := strings.Cut(strings.TrimSpace(item.Content), "\n")
		title = shorten(first, titleRunes)
	}

	return Item{
		Kind:       item.Kind,
		ID:         item.ID.String(),
		Title:      title,
		Snippet:    shorten(strings.Join(strings.Fields(item.Content), " "), snippetRunes),
		Archived:   item.Archived,
		Similarity: item.Similarity,
	}
}

func toAppItems(items []searchbus.Item) []Item {
	app := make([]Item, len(items))
	for i, item := range items {
		app[i] = toAppItem(item)
	}
	return app
}

func shorten(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
