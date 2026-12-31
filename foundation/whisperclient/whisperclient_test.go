package whisperclient_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/casebrophy/planner/foundation/whisperclient"
)

func TestTranscribe(t *testing.T) {
	wav := filepath.Join(t.TempDir(), "audio.wav")
	if err := os.WriteFile(wav, []byte("RIFF"), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		status  int
		body    string
		want    string
		wantErr bool
	}{
		{name: "segments", status: 200, body: `{"text":" Call the vet.\n Also buy milk.\n"}`, want: "Call the vet. Also buy milk."},
		{name: "silence", status: 200, body: `{"text":" [BLANK_AUDIO]\n"}`, want: ""},
		{name: "error with status 200", status: 200, body: `{"error":"failed to read audio data"}`, wantErr: true},
		{name: "plain text error", status: 200, body: `failed to process audio`, wantErr: true},
		{name: "no text", status: 200, body: `{}`, wantErr: true},
		{name: "loading", status: 503, body: `{"status":"loading model"}`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/inference" {
					t.Errorf("unexpected path %s", r.URL.Path)
				}
				if got := r.FormValue("language"); got != "en" {
					t.Errorf("expected language en, got %q", got)
				}
				f, _, err := r.FormFile("file")
				if err != nil {
					t.Errorf("reading file field: %s", err)
				} else if data, _ := io.ReadAll(f); string(data) != "RIFF" {
					t.Errorf("unexpected file content %q", data)
				}
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			client := whisperclient.New(whisperclient.Config{BaseURL: srv.URL, Language: "en"})
			got, err := client.Transcribe(context.Background(), wav)
			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error %v", err)
			}
			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}
