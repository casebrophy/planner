package recordingapp

import (
	"net/http"

	"github.com/casebrophy/planner/app/sdk/mid"
	"github.com/casebrophy/planner/app/sdk/mux"
	"github.com/casebrophy/planner/business/domain/rawinputbus"
	"github.com/casebrophy/planner/business/domain/rawinputbus/stores/rawinputdb"
	"github.com/casebrophy/planner/foundation/web"
)

type Routes struct{}

func (Routes) Add(a *web.App, cfg mux.Config) {
	// Recording needs somewhere to keep the audio.
	if cfg.RecordingBus == nil {
		return
	}

	riStore := rawinputdb.NewStore(cfg.Log, cfg.DB)
	riBus := rawinputbus.NewBusiness(cfg.Log, riStore)

	hdl := &app{
		log:          cfg.Log,
		db:           cfg.DB,
		rawInputBus:  riBus,
		recordingBus: cfg.RecordingBus,
	}
	authen := mid.Auth(cfg.APIKey)

	a.Handle(http.MethodPost, "/api/v1/recordings", hdl.create, mid.Auth(cfg.APIKey, cfg.UploadKey))
	a.Handle(http.MethodGet, "/api/v1/recordings/{recording_id}/audio", hdl.audio, authen)
	a.Handle(http.MethodPost, "/api/v1/recordings/{recording_id}/transcribe", hdl.transcribe, authen)
}
