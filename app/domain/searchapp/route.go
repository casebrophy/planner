package searchapp

import (
	"net/http"

	"github.com/casebrophy/planner/app/sdk/mid"
	"github.com/casebrophy/planner/app/sdk/mux"
	"github.com/casebrophy/planner/business/domain/searchbus"
	"github.com/casebrophy/planner/business/domain/searchbus/stores/searchdb"
	"github.com/casebrophy/planner/foundation/web"
)

type Routes struct{}

func (Routes) Add(a *web.App, cfg mux.Config) {
	searchBus := searchbus.NewBusiness(cfg.Log, searchdb.NewStore(cfg.Log, cfg.DB), cfg.EmbeddingBus)
	searchBus.WithAnswerer(cfg.Answerer, cfg.UserTimezone)

	hdl := &app{searchBus: searchBus}
	authen := mid.Auth(cfg.APIKey)

	a.Handle(http.MethodGet, "/api/v1/search/related", hdl.related, authen)
	a.Handle(http.MethodPost, "/api/v1/search/ask", hdl.ask, authen)
}
