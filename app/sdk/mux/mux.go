package mux

import (
	"net/http"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/casebrophy/planner/app/sdk/mid"
	"github.com/casebrophy/planner/business/domain/embeddingbus"
	"github.com/casebrophy/planner/business/domain/ingestbus/extractor"
	"github.com/casebrophy/planner/business/domain/knowledgegapbus"
	"github.com/casebrophy/planner/business/domain/recordingbus"
	"github.com/casebrophy/planner/business/domain/searchbus"
	"github.com/casebrophy/planner/business/domain/suggestionbus"
	"github.com/casebrophy/planner/foundation/claudecli"
	"github.com/casebrophy/planner/foundation/logger"
	"github.com/casebrophy/planner/foundation/ollamaclient"
	"github.com/casebrophy/planner/foundation/web"
)

type RouteAdder interface {
	Add(app *web.App, cfg Config)
}

type Config struct {
	Log              *logger.Logger
	DB               *sqlx.DB
	APIKey           string
	UploadKey        string // optional, only good for uploading recordings
	ClaudeCLI        *claudecli.Client
	CORSOrigins      []string
	SidecarURL       string
	OllamaURL        string
	OllamaModel      string
	OllamaEmbedModel string
	OllamaEnabled    bool
	OllamaClient     *ollamaclient.Client // nil when Ollama disabled
	Extractor        extractor.Extractor  // nil when AI extraction is disabled
	EmbeddingBus     *embeddingbus.Business
	KnowledgeGapBus  *knowledgegapbus.Business
	RecordingBus     *recordingbus.Business  // nil when recordings are not kept
	SuggestionBus    *suggestionbus.Business // nil when captures are not read
	Answerer         searchbus.Answerer      // nil when no model can answer questions
	UserTimezone     *time.Location
	Automation       bool // when false, captures wait in the inbox and nothing generates follow-ups
}

func WebAPI(cfg Config, routeAdders ...RouteAdder) http.Handler {
	app := web.NewApp(
		cfg.Log,
		mid.Logger(cfg.Log),
		mid.Errors(cfg.Log),
		mid.Panics(cfg.Log),
	)

	if len(cfg.CORSOrigins) > 0 {
		app.EnableCORS(cfg.CORSOrigins)
	}

	for _, ra := range routeAdders {
		ra.Add(app, cfg)
	}

	return app
}
