package users_service

import (
	"context"
	core_domain "simple-payment/internal/core/domain"
	"uuid"
)

type UsersService struct {
	userRepository UsersRepository
}

func NewUsersService(userRepository UsersRepository) *UsersService {
	return &UsersService{
		userRepository: userRepository,
	}
}

type UsersRepository interface {
	CreateUser(
		ctx context.Context,
		user core_domain.User,
	) (core_domain.User, error)

	GetUsers(
		ctx context.Context,
		pagination core_domain.Pagination,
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
		user core_domain.User,
	) (core_domain.User, error)
}
