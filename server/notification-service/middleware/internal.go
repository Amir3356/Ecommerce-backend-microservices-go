package middleware

import (
	"crypto/subtle"
	"net/http"

	"go.laravel.com/web"

	"notification-service/services"
)

// InternalOnly admits only other services: the request must carry the
// shared INTERNAL_API_KEY in its X-Internal-Key header. With no key
// configured, every internal request is refused.
type InternalOnly struct{}

func (InternalOnly) Handle(r *web.Request, next web.Next) *web.Response {
	want := services.From(r).InternalKey
	got := r.Header.Get("X-Internal-Key")
	if want == "" || subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
