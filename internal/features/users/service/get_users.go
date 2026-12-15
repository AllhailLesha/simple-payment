package users_service

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
)

func (s *UsersService) GetUsers(
	ctx context.Context,
	limit *int,
	offset *int,
) ([]core_domain.User, error) {
	pagination := core_domain.NewPagination(limit, offset)
	if err := pagination.Validate(); err != nil {
		return []core_domain.User{}, fmt.Errorf(
			"validate pagination param: %w",
			err,
		)
	}

	userDomains, err := s.userRepository.GetUsers(ctx, pagination)

	if err != nil {
		return nil, fmt.Errorf(
			"get users from repository: %w",
			err,
		)
	}

	return userDomains, nil
}
