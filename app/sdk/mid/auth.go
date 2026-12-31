package mid

import (
	"context"
	"crypto/subtle"
	"fmt"
	"net/http"
	"strings"

	"github.com/casebrophy/planner/app/sdk/errs"
	"github.com/casebrophy/planner/foundation/web"
)

// Auth requires one of the given keys. Empty keys never match, so an optional key can
// be passed as it is configured.
func Auth(keys ...string) web.MidFunc {
	return func(handler web.HandlerFunc) web.HandlerFunc {
		return func(ctx context.Context, r *http.Request) web.Encoder {
			key := r.Header.Get("X-API-Key")
			if key == "" {
				auth := r.Header.Get("Authorization")
				if strings.HasPrefix(auth, "Bearer ") {
					key = strings.TrimPrefix(auth, "Bearer ")
				}
			}

			if key == "" {
				return errs.New(errs.Unauthenticated, fmt.Errorf("missing api key"))
			}

			for _, k := range keys {
				if k != "" && subtle.ConstantTimeCompare([]byte(key), []byte(k)) == 1 {
					return handler(ctx, r)
				}
			}

			return errs.New(errs.Unauthenticated, fmt.Errorf("invalid api key"))
		}
	}
}
