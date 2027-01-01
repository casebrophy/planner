package rawinputapp

import (
	"net/http"

	"github.com/casebrophy/planner/app/sdk/mid"
	"github.com/casebrophy/planner/app/sdk/mux"
	"github.com/casebrophy/planner/business/domain/notebus"
	"github.com/casebrophy/planner/business/domain/notebus/stores/notedb"
	"github.com/casebrophy/planner/business/domain/rawinputbus"
	"github.com/casebrophy/planner/business/domain/rawinputbus/stores/rawinputdb"
	"github.com/casebrophy/planner/business/domain/recordingbus"
	"github.com/casebrophy/planner/business/domain/recordingbus/stores/recordingdb"
	"github.com/casebrophy/planner/business/domain/taskbus"
	"github.com/casebrophy/planner/business/domain/taskbus/stores/taskdb"
	"github.com/casebrophy/planner/foundation/web"
)

type Routes struct{}

func (Routes) Add(a *web.App, cfg mux.Config) {
	riStore := rawinputdb.NewStore(cfg.Log, cfg.DB)
	riBus := rawinputbus.NewBusiness(cfg.Log, riStore)

	taskStore := taskdb.NewStore(cfg.Log, cfg.DB)
	depStore := taskdb.NewDependencyStore(cfg.Log, cfg.DB)
	taskBus := taskbus.NewBusiness(cfg.Log, taskStore, depStore)

	noteStore := notedb.NewStore(cfg.Log, cfg.DB)
	noteBus := notebus.NewBusiness(cfg.Log, noteStore)

	recStore := recordingdb.NewStore(cfg.Log, cfg.DB)
	recBus := recordingbus.NewBusiness(cfg.Log, recStore, nil)

	hdl := &app{
		log:           cfg.Log,
		db:            cfg.DB,
		rawInputBus:   riBus,
		taskBus:       taskBus,
		noteBus:       noteBus,
		recordingBus:  recBus,
		embeddingBus:  cfg.EmbeddingBus,
		suggestionBus: cfg.SuggestionBus,
	}
	authen := mid.Auth(cfg.APIKey)

	a.Handle(http.MethodGet, "/api/v1/raw-inputs", hdl.queryAll, authen)
	a.Handle(http.MethodGet, "/api/v1/raw-inputs/{raw_input_id}", hdl.queryByID, authen)
	a.Handle(http.MethodPost, "/api/v1/raw-inputs/{raw_input_id}/reprocess", hdl.reprocess, authen)

	a.Handle(http.MethodPost, "/api/v1/raw-inputs", hdl.capture, authen)
	a.Handle(http.MethodPut, "/api/v1/raw-inputs/{raw_input_id}", hdl.update, authen)
	a.Handle(http.MethodPost, "/api/v1/raw-inputs/{raw_input_id}/file", hdl.file, authen)
	a.Handle(http.MethodPost, "/api/v1/raw-inputs/{raw_input_id}/accept", hdl.accept, authen)
	a.Handle(http.MethodPost, "/api/v1/raw-inputs/{raw_input_id}/suggest", hdl.suggest, authen)
	a.Handle(http.MethodPost, "/api/v1/raw-inputs/{raw_input_id}/discard", hdl.discard, authen)
	a.Handle(http.MethodPost, "/api/v1/raw-inputs/{raw_input_id}/restore", hdl.restore, authen)
}
