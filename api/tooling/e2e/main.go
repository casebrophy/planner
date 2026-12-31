// e2e prepares what the browser tests need besides the planner itself: an empty
// database, and stand-ins for Whisper and the Claude sidecar. Playwright starts it,
// see api/services/frontend/web/playwright.config.ts.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/ardanlabs/conf"

	"github.com/casebrophy/planner/business/sdk/migrate"
	"github.com/casebrophy/planner/business/sdk/sqldb"
	"github.com/casebrophy/planner/foundation/logger"
)

// dbName is dropped on every run, so it is fixed here and can't be pointed at the
// database with real data.
const dbName = "planner_e2e"

func main() {
	log := logger.New(os.Stdout, logger.LevelInfo, "e2e")

	if err := run(log); err != nil {
		log.Error(context.Background(), "startup", "error", err)
		os.Exit(1)
	}
}

func run(log *logger.Logger) error {
	cfg := struct {
		DB       sqldb.Config
		StandIns struct {
			Host string `conf:"default:127.0.0.1:18090"`
		}
	}{}

	const prefix = "PLANNER"
	if err := conf.Parse(os.Args[1:], prefix, &cfg); err != nil {
		if err == conf.ErrHelpWanted {
			return nil
		}
		return fmt.Errorf("parsing config: %w", err)
	}

	ctx := context.Background()

	// Listening first means that a second run stops here and leaves the database alone.
	listener, err := net.Listen("tcp", cfg.StandIns.Host)
	if err != nil {
		return fmt.Errorf("listening: %w", err)
	}

	if err := resetDatabase(ctx, cfg.DB); err != nil {
		return fmt.Errorf("resetting database: %w", err)
	}
	log.Info(ctx, "startup", "status", "database ready", "name", dbName)

	srv := http.Server{
		Handler:           newStandIns(log).routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Info(ctx, "startup", "status", "stand-ins started", "host", cfg.StandIns.Host)
	return srv.Serve(listener)
}

// resetDatabase replaces the test database with an empty, migrated one.
func resetDatabase(ctx context.Context, cfg sqldb.Config) error {
	cfg.Name = "postgres"
	admin, err := sqldb.Open(cfg)
	if err != nil {
		return fmt.Errorf("connecting to db: %w", err)
	}
	defer admin.Close()

	if _, err := admin.ExecContext(ctx, "DROP DATABASE IF EXISTS "+dbName+" WITH (FORCE)"); err != nil {
		return fmt.Errorf("drop: %w", err)
	}
	if _, err := admin.ExecContext(ctx, "CREATE DATABASE "+dbName); err != nil {
		return fmt.Errorf("create: %w", err)
	}

	cfg.Name = dbName
	db, err := sqldb.Open(cfg)
	if err != nil {
		return fmt.Errorf("connecting to test db: %w", err)
	}
	defer db.Close()

	return migrate.Migrate(ctx, db)
}

// reply is what the sidecar answers to a prompt that contains Match.
type reply struct {
	Match string          `json:"match"`
	Reply json.RawMessage `json:"reply"`
}

// standIns answers in place of Whisper and the sidecar. The tests tell it what to say.
type standIns struct {
	log        *logger.Logger
	mu         sync.Mutex
	transcript string
	replies    []reply
}

func newStandIns(log *logger.Logger) *standIns {
	return &standIns{log: log}
}

func (s *standIns) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {})
	mux.HandleFunc("POST /transcript", s.setTranscript)
	mux.HandleFunc("POST /replies", s.addReply)
	mux.HandleFunc("POST /whisper/inference", s.transcribe)
	mux.HandleFunc("POST /sidecar/inference", s.infer)
	return mux
}

func (s *standIns) setTranscript(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.transcript = input.Text
}

func (s *standIns) addReply(w http.ResponseWriter, r *http.Request) {
	var input reply
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.replies = append(s.replies, input)
}

// transcribe answers like the whisper.cpp server. The audio is only checked for being
// the WAV file the planner should send.
func (s *standIns) transcribe(w http.ResponseWriter, r *http.Request) {
	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	header := make([]byte, 4)
	if _, err := io.ReadFull(file, header); err != nil || string(header) != "RIFF" {
		s.respond(w, map[string]string{"error": "failed to read audio data"})
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.respond(w, map[string]string{"text": s.transcript})
}

// infer answers like the sidecar. Without a reply for the prompt there are no
// suggestions, and a question fails as it does when Claude can't be reached.
func (s *standIns) infer(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Prompt string `json:"prompt"`
		Schema string `json:"schema"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	for _, rp := range s.replies {
		if strings.Contains(input.Prompt, rp.Match) {
			s.respondCLI(w, rp.Reply)
			return
		}
	}

	if strings.Contains(input.Schema, `"answer"`) {
		http.Error(w, "no reply for this question", http.StatusBadGateway)
		return
	}
	s.respondCLI(w, json.RawMessage(`{"items":[]}`))
}

// respondCLI wraps a reply in the two envelopes the planner gets: the sidecar's, and
// inside it the one from the Claude Code CLI.
func (s *standIns) respondCLI(w http.ResponseWriter, output json.RawMessage) {
	cli, err := json.Marshal(map[string]any{"type": "result", "result": "", "structured_output": output})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.respond(w, map[string]string{"result": string(cli)})
}

func (s *standIns) respond(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(body); err != nil {
		s.log.Error(context.Background(), "respond", "error", err)
	}
}
