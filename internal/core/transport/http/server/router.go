package core_http_server

import (
	"fmt"
	"net/http"
)

type APIVersion string

var (
	APIVersionV1 = APIVersion("v1")
)

type APIVersionRouter struct {
	*http.ServeMux
	apiVersion APIVersion
	routes     []Route
}

func NewAPIVersionRouter(
	apiVersion APIVersion,
) *APIVersionRouter {
	return &APIVersionRouter{
		ServeMux:   http.NewServeMux(),
		apiVersion: apiVersion,
	}
}

func (r *APIVersionRouter) AddRoutes(routes ...Route) {
	r.routes = append(r.routes, routes...)
}

func (r *APIVersionRouter) Handlers() map[string]http.Handler {
	handlers := make(map[string]http.Handler, len(r.routes))

	for _, route := range r.routes {
		pattern := fmt.Sprintf(
			"%s /api/%s%s",
			route.Method,
			r.apiVersion,
			route.Path,
		)

		handler := route.WithMiddleware()

		handlers[pattern] = handler
	}

	return handlers
}
