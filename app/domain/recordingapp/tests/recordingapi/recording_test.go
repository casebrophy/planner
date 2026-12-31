package recordingapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/casebrophy/planner/app/domain/rawinputapp"
	"github.com/casebrophy/planner/app/domain/recordingapp"
	"github.com/casebrophy/planner/app/sdk/apitest"
	"github.com/casebrophy/planner/app/sdk/mux"
	"github.com/casebrophy/planner/app/sdk/query"
	"github.com/casebrophy/planner/business/domain/recordingbus"
	"github.com/casebrophy/planner/business/domain/recordingbus/stores/recordingdb"
	"github.com/casebrophy/planner/business/domain/recordingbus/stores/recordingfile"
	"github.com/casebrophy/planner/foundation/ffmpeg"
)

// fakeConverter copies instead of converting, and refuses anything that isn't "audio".
type fakeConverter struct{}

func (fakeConverter) ToWAV(_ context.Context, src string, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(string(data), "audio") {
		return ffmpeg.ErrUnreadable
	}
	return os.WriteFile(dst, make([]byte, 64000), 0o600)
}

func (fakeConverter) ToPlayback(_ context.Context, _ string, dst string) error {
	return os.WriteFile(dst, []byte("playback copy"), 0o600)
}

type fakeTranscriber struct {
	text string
	err  error
}

func (f *fakeTranscriber) Transcribe(context.Context, string) (string, error) {
	return f.text, f.err
}

type suite struct {
	test        *apitest.Test
	bus         *recordingbus.Business
	transcriber *fakeTranscriber
}

func newSuite(t *testing.T, name string, opts ...func(*mux.Config)) *suite {
	t.Helper()

	files, err := recordingfile.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	s := &suite{transcriber: &fakeTranscriber{}}
	s.test = apitest.New(t, name, func(cfg *mux.Config) {
		cfg.Automation = false
		s.bus = recordingbus.NewBusiness(cfg.Log, recordingdb.NewStore(cfg.Log, cfg.DB), files)
		s.bus.WithTranscription(fakeConverter{}, s.transcriber)
		cfg.RecordingBus = s.bus
		for _, opt := range opts {
			opt(cfg)
		}
	})
	return s
}

func (s *suite) call(t *testing.T, method string, url string, contentType string, body string, status int, dest any) *httptest.ResponseRecorder {
	t.Helper()

	r := httptest.NewRequest(method, url, strings.NewReader(body))
	r.Header.Set("X-API-Key", apitest.TestAPIKey)
	r.Header.Set("Content-Type", contentType)
	w := httptest.NewRecorder()
	s.test.ServeHTTP(w, r)

	if w.Code != status {
		t.Fatalf("%s %s: expected status %d, got %d: %s", method, url, status, w.Code, w.Body.String())
	}
	if dest != nil {
		if err := json.Unmarshal(w.Body.Bytes(), dest); err != nil {
			t.Fatalf("decoding response: %s", err)
		}
	}
	return w
}

func (s *suite) upload(t *testing.T, body string) recordingapp.Recording {
	t.Helper()

	var rec recordingapp.Recording
	s.call(t, http.MethodPost, "/api/v1/recordings", "audio/webm;codecs=opus", body, http.StatusOK, &rec)
	return rec
}

func (s *suite) transcribeNext(t *testing.T) {
	t.Helper()

	more, err := s.bus.TranscribeNext(context.Background())
	if err != nil {
		t.Fatalf("TranscribeNext: %s", err)
	}
	if !more {
		t.Fatal("expected a recording to be waiting")
	}
}

func (s *suite) item(t *testing.T, id string) rawinputapp.RawInput {
	t.Helper()

	var item rawinputapp.RawInput
	s.call(t, http.MethodGet, "/api/v1/raw-inputs/"+id, "", "", http.StatusOK, &item)
	if item.Recording == nil {
		t.Fatal("expected the item to have a recording")
	}
	return item
}

func Test_RecordingIsKeptAndTranscribed(t *testing.T) {
	t.Parallel()

	s := newSuite(t, "Test_RecordingIsKeptAndTranscribed")
	s.transcriber.text = "Call the bet"

	// In the inbox at once, before there is any text.
	rec := s.upload(t, "audio bytes")
	if item := s.item(t, rec.RawInputID); item.Status != "inbox" || item.RawContent != "" || item.Recording.Status != "pending" {
		t.Fatalf("unexpected item before transcription: %+v", item)
	}

	audioURL := "/api/v1/recordings/" + rec.ID + "/audio"
	w := s.call(t, http.MethodGet, audioURL, "", "", http.StatusOK, nil)
	if w.Body.String() != "audio bytes" || w.Header().Get("Content-Type") != "audio/webm" {
		t.Errorf("expected the original audio, got %q as %s", w.Body.String(), w.Header().Get("Content-Type"))
	}

	s.transcribeNext(t)

	var list query.Result[rawinputapp.RawInput]
	s.call(t, http.MethodGet, "/api/v1/raw-inputs?status=inbox&page=1&rows=10", "", "", http.StatusOK, &list)
	if len(list.Items) != 1 || list.Items[0].RawContent != "Call the bet" || list.Items[0].Recording.Status != "done" {
		t.Fatalf("unexpected inbox after transcription: %+v", list.Items)
	}
	if d := list.Items[0].Recording.DurationMS; d == nil || *d != 2000 {
		t.Errorf("expected a duration of 2000 ms, got %v", d)
	}

	w = s.call(t, http.MethodGet, audioURL, "", "", http.StatusOK, nil)
	if w.Body.String() != "playback copy" || w.Header().Get("Content-Type") != "audio/mpeg" {
		t.Errorf("expected the playback copy, got %q as %s", w.Body.String(), w.Header().Get("Content-Type"))
	}

	// A new transcription replaces the old one, but never a correction.
	s.transcriber.text = "Call the vet!"
	s.call(t, http.MethodPost, "/api/v1/recordings/"+rec.ID+"/transcribe", "", "", http.StatusOK, nil)
	s.transcribeNext(t)
	if got := s.item(t, rec.RawInputID).RawContent; got != "Call the vet!" {
		t.Errorf("expected the new transcript, got %q", got)
	}

	s.call(t, http.MethodPut, "/api/v1/raw-inputs/"+rec.RawInputID, "", `{"content":"Call the vet on Monday"}`, http.StatusOK, nil)
	s.transcriber.text = "Call the bet"
	s.call(t, http.MethodPost, "/api/v1/recordings/"+rec.ID+"/transcribe", "", "", http.StatusOK, nil)
	s.transcribeNext(t)
	if got := s.item(t, rec.RawInputID).RawContent; got != "Call the vet on Monday" {
		t.Errorf("a correction was overwritten with %q", got)
	}

	// The recording stays reachable from what the item becomes.
	var filed rawinputapp.FileResult
	s.call(t, http.MethodPost, "/api/v1/raw-inputs/"+rec.RawInputID+"/file", "", `{"kind":"note"}`, http.StatusOK, &filed)
	if filed.RawInput.Recording == nil || filed.RawInput.Recording.ID != rec.ID {
		t.Error("expected the filed item to keep its recording")
	}
	s.call(t, http.MethodPut, "/api/v1/raw-inputs/"+rec.RawInputID, "", `{"content":"too late"}`, http.StatusNotFound, nil)
}

func Test_RecordingFailures(t *testing.T) {
	t.Parallel()

	s := newSuite(t, "Test_RecordingFailures")

	// The server being away is retried later and the item stays usable.
	s.transcriber.err = errors.New("connection refused")
	rec := s.upload(t, "audio bytes")
	s.transcribeNext(t)
	if got := s.item(t, rec.RawInputID).Recording.Status; got != "pending" {
		t.Errorf("expected the recording to wait for another try, got %s", got)
	}
	if more, err := s.bus.TranscribeNext(context.Background()); more || err != nil {
		t.Errorf("expected nothing to do until the backoff has passed, got %v, %v", more, err)
	}

	// Trying again by hand doesn't wait.
	s.transcriber.err = nil
	s.transcriber.text = "hello"
	s.call(t, http.MethodPost, "/api/v1/recordings/"+rec.ID+"/transcribe", "", "", http.StatusOK, nil)
	s.transcribeNext(t)
	if got := s.item(t, rec.RawInputID).RawContent; got != "hello" {
		t.Errorf("expected the text after a retry, got %q", got)
	}

	// Something that isn't audio fails at once, with a reason.
	bad := s.upload(t, "a text file")
	s.transcribeNext(t)
	if got := s.item(t, bad.RawInputID).Recording; got.Status != "failed" || got.Error == nil {
		t.Errorf("expected a failure with a reason, got %+v", got)
	}

	// Without a transcriber the audio is still kept.
	s.bus.WithTranscription(fakeConverter{}, nil)
	kept := s.upload(t, "audio bytes")
	s.transcribeNext(t)
	if got := s.item(t, kept.RawInputID).Recording; got.Status != "failed" || got.DurationMS == nil {
		t.Errorf("expected the recording to be kept without text, got %+v", got)
	}
	s.call(t, http.MethodPost, "/api/v1/raw-inputs/"+kept.RawInputID+"/file", "", `{"kind":"note"}`, http.StatusBadRequest, nil)
}

func Test_RecordingUpload(t *testing.T) {
	t.Parallel()

	s := newSuite(t, "Test_RecordingUpload")

	// Repeating an upload doesn't make a second item.
	id := uuid.NewString()
	var first, second recordingapp.Recording
	s.call(t, http.MethodPost, "/api/v1/recordings?id="+id, "audio/mp4", "audio one", http.StatusOK, &first)
	s.call(t, http.MethodPost, "/api/v1/recordings?id="+id, "audio/mp4", "audio one", http.StatusOK, &second)
	if first.ID != id || second.RawInputID != first.RawInputID {
		t.Errorf("expected the same recording twice, got %+v and %+v", first, second)
	}

	s.call(t, http.MethodPost, "/api/v1/recordings", "audio/mp4", "", http.StatusBadRequest, nil)
	s.call(t, http.MethodPost, "/api/v1/recordings?id=nope", "audio/mp4", "audio", http.StatusBadRequest, nil)
	s.call(t, http.MethodGet, "/api/v1/recordings/"+uuid.NewString()+"/audio", "", "", http.StatusNotFound, nil)

	// A page can't be stored and served back as a page.
	var page recordingapp.Recording
	s.call(t, http.MethodPost, "/api/v1/recordings", "text/html", "<script>", http.StatusOK, &page)
	r := httptest.NewRequest(http.MethodGet, "/api/v1/recordings/"+page.ID+"/audio", nil)
	r.Header.Set("X-API-Key", apitest.TestAPIKey)
	r.Header.Set("Range", "bytes=0-3")
	w := httptest.NewRecorder()
	s.test.ServeHTTP(w, r)
	if w.Code != http.StatusPartialContent || w.Header().Get("Content-Type") != "application/octet-stream" {
		t.Errorf("expected a partial binary response, got %d %s", w.Code, w.Header().Get("Content-Type"))
	}
}

func Test_RecordingUploadKey(t *testing.T) {
	t.Parallel()

	s := newSuite(t, "Test_RecordingUploadKey", func(cfg *mux.Config) { cfg.UploadKey = "upload-only" })

	do := func(method string, url string, key string) int {
		r := httptest.NewRequest(method, url, strings.NewReader("audio bytes"))
		r.Header.Set("X-API-Key", key)
		w := httptest.NewRecorder()
		s.test.ServeHTTP(w, r)
		return w.Code
	}

	id := uuid.NewString()
	if got := do(http.MethodPost, "/api/v1/recordings?id="+id, "upload-only"); got != http.StatusOK {
		t.Errorf("expected the upload key to upload, got %d", got)
	}
	if got := do(http.MethodPost, "/api/v1/recordings", "wrong"); got != http.StatusUnauthorized {
		t.Errorf("expected a wrong key to be refused, got %d", got)
	}
	for _, url := range []string{"/api/v1/recordings/" + id + "/audio", "/api/v1/raw-inputs?page=1&rows=10", "/api/v1/tasks?page=1&rows=10"} {
		if got := do(http.MethodGet, url, "upload-only"); got != http.StatusUnauthorized {
			t.Errorf("%s: expected the upload key to be refused, got %d", url, got)
		}
	}

	// Without a second key configured, an empty one doesn't open anything.
	s = newSuite(t, "Test_RecordingUploadKeyUnset")
	if got := do(http.MethodPost, "/api/v1/recordings", ""); got != http.StatusUnauthorized {
		t.Errorf("expected no key to be refused, got %d", got)
	}
}

func Test_RecordingRecordedAt(t *testing.T) {
	t.Parallel()

	s := newSuite(t, "Test_RecordingRecordedAt")

	var rec recordingapp.Recording
	s.call(t, http.MethodPost, "/api/v1/recordings?recorded_at=2026-03-04T05:06:07Z", "audio/wav", "audio", http.StatusOK, &rec)
	got, err := time.Parse(time.RFC3339, s.item(t, rec.RawInputID).CreatedAt)
	if err != nil || !got.Equal(time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)) {
		t.Errorf("expected the item to have the time it was recorded, got %v, %v", got, err)
	}

	s.call(t, http.MethodPost, "/api/v1/recordings?recorded_at=2199-01-01T00:00:00Z", "audio/wav", "audio", http.StatusOK, &rec)
	got, err = time.Parse(time.RFC3339, s.item(t, rec.RawInputID).CreatedAt)
	if err != nil || got.After(time.Now()) {
		t.Errorf("expected a time in the future to become now, got %v, %v", got, err)
	}

	s.call(t, http.MethodPost, "/api/v1/recordings?recorded_at=yesterday", "audio/wav", "audio", http.StatusBadRequest, nil)
}
