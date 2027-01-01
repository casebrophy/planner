package embeddingbus

import "fmt"

// The text embedded for a source is built here so that every writer agrees. The
// indexer compares it with what is stored, and embeds again when they differ.

// TaskContent returns the text embedded for a task.
// embeddingdb.QueryNextStale builds the same text in SQL.
func TaskContent(title string, description string) string {
	if description == "" {
		return title
	}
	return title + "\n" + description
}

// EventContent returns the text embedded for an event.
func EventContent(title string, description string) string {
	return fmt.Sprintf("Event: %s\nDescription: %s", title, description)
}
