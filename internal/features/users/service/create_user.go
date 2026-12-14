package users_service

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
)

func (s *UsersService) CreateUser(
	ctx context.Context,
	name string,
) (core_domain.User, error) {
	userDomain := core_domain.CreateUser(name)

	if err := userDomain.Validate(); err != nil {
		return core_domain.User{}, fmt.Errorf("validate user domain: %w", err)
	}

	// вызов уровня репозитория

	userDomain, err := s.userRepository.CreateUser(ctx, userDomain)

	if err != nil {
		return core_domain.User{}, fmt.Errorf("create user in repository: %w", err)
	}

	// возвращаем домменную сущность в транспортный уровень

	return userDomain, nil
}
