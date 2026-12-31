package recordingapp

import (
	"encoding/json"
	"fmt"
	"mime"
	"strings"
	"time"

	"github.com/casebrophy/planner/business/domain/recordingbus"
)

// Recording is the response for an upload and for a retry.
type Recording struct {
	ID         string  `json:"id"`
	RawInputID string  `json:"rawInputId"`
	Status     string  `json:"status"`
	Error      *string `json:"error,omitempty"`
	DurationMS *int    `json:"durationMs,omitempty"`
}

func (r Recording) Encode() ([]byte, string, error) {
	data, err := json.Marshal(r)
	return data, "application/json", err
}

func toAppRecording(rec recordingbus.Recording) Recording {
	return Recording{
		ID:         rec.ID.String(),
		RawInputID: rec.RawInputID.String(),
		Status:     rec.Status.String(),
		Error:      rec.Error,
		DurationMS: rec.DurationMS,
	}
}

// parseRecordedAt returns nil when there is no time. A device whose clock runs ahead is
// taken to mean now, so its recordings don't stay on top of the inbox.
func parseRecordedAt(v string) (*time.Time, error) {
	if v == "" {
		return nil, nil
	}

	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return nil, fmt.Errorf("recorded_at: %w", err)
	}

	if now := time.Now(); t.After(now) {
		t = now
	}
	return &t, nil
}

// audioContentType keeps only audio and video types. The type is sent back when the
// file is played, and anything else could be run by the browser as a page.
func audioContentType(header string) string {
	ct, _, err := mime.ParseMediaType(header)
	if err != nil || !(strings.HasPrefix(ct, "audio/") || strings.HasPrefix(ct, "video/")) {
		return "application/octet-stream"
	}
	return ct
}
