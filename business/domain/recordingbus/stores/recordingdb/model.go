package recordingdb

import (
	"time"

	"github.com/google/uuid"

	"github.com/casebrophy/planner/business/domain/recordingbus"
	"github.com/casebrophy/planner/business/types/recordingstatus"
)

type recordingDB struct {
	ID            uuid.UUID  `db:"recording_id"`
	RawInputID    uuid.UUID  `db:"raw_input_id"`
	ContentType   string     `db:"content_type"`
	SizeBytes     int64      `db:"size_bytes"`
	DurationMS    *int       `db:"duration_ms"`
	Status        string     `db:"status"`
	Transcript    string     `db:"transcript"`
	Error         *string    `db:"error"`
	Attempts      int        `db:"attempts"`
	NextAttemptAt *time.Time `db:"next_attempt_at"`
	CreatedAt     time.Time  `db:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at"`
}

func toDBRecording(rec recordingbus.Recording) recordingDB {
	return recordingDB{
		ID:            rec.ID,
		RawInputID:    rec.RawInputID,
		ContentType:   rec.ContentType,
		SizeBytes:     rec.SizeBytes,
		DurationMS:    rec.DurationMS,
		Status:        rec.Status.String(),
		Transcript:    rec.Transcript,
		Error:         rec.Error,
		Attempts:      rec.Attempts,
		NextAttemptAt: rec.NextAttemptAt,
		CreatedAt:     rec.CreatedAt,
		UpdatedAt:     rec.UpdatedAt,
	}
}

func toBusRecording(rec recordingDB) recordingbus.Recording {
	return recordingbus.Recording{
		ID:            rec.ID,
		RawInputID:    rec.RawInputID,
		ContentType:   rec.ContentType,
		SizeBytes:     rec.SizeBytes,
		DurationMS:    rec.DurationMS,
		Status:        recordingstatus.MustParse(rec.Status),
		Transcript:    rec.Transcript,
		Error:         rec.Error,
		Attempts:      rec.Attempts,
		NextAttemptAt: rec.NextAttemptAt,
		CreatedAt:     rec.CreatedAt,
		UpdatedAt:     rec.UpdatedAt,
	}
}

func toBusRecordings(recs []recordingDB) []recordingbus.Recording {
	items := make([]recordingbus.Recording, len(recs))
	for i, rec := range recs {
		items[i] = toBusRecording(rec)
	}
	return items
}
