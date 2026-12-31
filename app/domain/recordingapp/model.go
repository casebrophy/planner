package recordingapp

import (
	"encoding/json"
	"mime"
	"strings"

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

// audioContentType keeps only audio and video types. The type is sent back when the
// file is played, and anything else could be run by the browser as a page.
func audioContentType(header string) string {
	ct, _, err := mime.ParseMediaType(header)
	if err != nil || !(strings.HasPrefix(ct, "audio/") || strings.HasPrefix(ct, "video/")) {
		return "application/octet-stream"
	}
	return ct
}
