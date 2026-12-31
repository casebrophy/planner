package recordingbus

import (
	"time"

	"github.com/google/uuid"

	"github.com/casebrophy/planner/business/types/recordingstatus"
)

// Recording is a voice capture. The audio is kept in a file, so a bad transcription
// can always be checked against what was said.
type Recording struct {
	ID            uuid.UUID
	RawInputID    uuid.UUID
	ContentType   string
	SizeBytes     int64
	DurationMS    *int
	Status        recordingstatus.Status
	Transcript    string
	Error         *string
	Attempts      int
	NextAttemptAt *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type NewRecording struct {
	ID          uuid.UUID
	RawInputID  uuid.UUID
	ContentType string
	SizeBytes   int64
}

// Audio locates a file that can be played.
type Audio struct {
	Path        string
	ContentType string
}
