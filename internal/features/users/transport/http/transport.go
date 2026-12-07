package users_transport_http

import "context"

type UsersHTTPHandler struct {
	usersService UserService
}

type UserService interface {
	CreateUser(ctx context.Context, name string)
}
