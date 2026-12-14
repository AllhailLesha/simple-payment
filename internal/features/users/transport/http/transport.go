package users_transport_http

import (
	"context"
	"net/http"
	core_domain "simple-payment/internal/core/domain"
	core_http_server "simple-payment/internal/core/transport/http/server"
	"uuid"
)

type UsersHTTPHandler struct {
	usersService UserService
}

func NewUserHTTPHandler(usersService UserService) *UsersHTTPHandler {
	return &UsersHTTPHandler{
		usersService: usersService,
	}
}

type UserService interface {
	CreateUser(
		ctx context.Context,
		name string,
	) (core_domain.User, error)

	GetUsers(
		ctx context.Context,
		limit *int,
		offset *int,
	) ([]core_domain.User, error)

	GetUser(
		ctx context.Context,
		id uuid.UUID,
	) (core_domain.User, error)

	DeleteUser(
		ctx context.Context,
		id uuid.UUID,
	) error

	PatchUser(
		ctx context.Context,
		id uuid.UUID,
		patchUser core_domain.UserPatch,
	) (core_domain.User, error)
}

func (h *UsersHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/users",
			Handler: h.CreateUser,
		},
		{
			Method:  http.MethodGet,
			Path:    "/users",
			Handler: h.GetUsers,
		},
		{
			Method:  http.MethodGet,
			Path:    "/users/{id}",
			Handler: h.GetUser,
		},
		{
			Method:  http.MethodDelete,
			Path:    "/users/{id}",
			Handler: h.DeleteUser,
		},
		{
			Method:  http.MethodPatch,
			Path:    "/users/{id}",
			Handler: h.PatchUser,
		},
	}
}
