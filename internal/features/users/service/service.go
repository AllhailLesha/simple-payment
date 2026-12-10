package users_service

import (
	"context"
	core_domain "simple-payment/internal/core/domain"
)

type UserService struct {
	userRepository UserRepository
}

type UserRepository interface {
	CreateUser(
		ctx context.Context,
		name string,
	) (core_domain.User, error)
}
