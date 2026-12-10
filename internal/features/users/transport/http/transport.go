package users_transport_http

import (
	"context"
	core_domain "simple-payment/internal/core/domain"
)

type UsersHTTPHandler struct {
	usersService UserService
}

type UserService interface {
	CreateUser(
		ctx context.Context,
		name string,
	) (core_domain.User, error)
}
