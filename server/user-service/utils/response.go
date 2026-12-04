package utils

import (
	"strconv"

	"go.laravel.com/web"
)

// RouteID reads the {id} route parameter. ok is false when it is missing
// or not a positive whole number; callers answer that with a 404.
func RouteID(r *web.Request) (id int64, ok bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	return id, err == nil && id > 0
}

// Message answers with {"message": text} and the given HTTP status.
func Message(status int, text string) *web.Response {
	return web.JSON(map[string]string{"message": text}).WithStatus(status)
}
