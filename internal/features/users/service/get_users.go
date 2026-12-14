package users_service

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	core_errors "simple-payment/internal/core/errros"
)

func (s *UsersService) GetUsers(
	ctx context.Context,
	limit *int,
	offset *int,
) ([]core_domain.User, error) {
	if limit != nil && *limit < 0 {
		return nil, fmt.Errorf(
			"query param `limit` must be more then zero: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if offset != nil && *offset < 0 {
		return nil, fmt.Errorf(
			"query param `offset` must be more then zero: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	userDomains, err := s.userRepository.GetUsers(ctx, limit, offset)

	if err != nil {
		return nil, fmt.Errorf(
			"get users from repository: %w",
			err,
		)
	}

	return userDomains, nil
}
