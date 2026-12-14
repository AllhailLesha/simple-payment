package users_service

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	"uuid"
)

func (s *UsersService) GetUser(
	ctx context.Context,
	id uuid.UUID,
) (core_domain.User, error) {
	userDomain, err := s.userRepository.GetUser(ctx, id)

	if err != nil {
		return core_domain.User{}, fmt.Errorf(
			"get user form repository: %w",
			err,
		)
	}

	return userDomain, nil
}
