package users_service

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	"uuid"
)

func (s *UsersService) PatchUser(
	ctx context.Context,
	id uuid.UUID,
	patchUser core_domain.UserPatch,
) (core_domain.User, error) {
	user, err := s.userRepository.GetUser(ctx, id)

	if err != nil {
		return core_domain.User{}, fmt.Errorf(
			"get user from repository: %w",
			err,
		)
	}

	if err := user.ApplyPatch(patchUser); err != nil {
		return core_domain.User{}, fmt.Errorf(
			"Apply patch to user: %w",
			err,
		)
	}

	userDomain, err := s.userRepository.PatchUser(ctx, user)

	if err != nil {
		return core_domain.User{}, fmt.Errorf(
			"patch user repository: %w",
			err,
		)
	}

	return userDomain, nil
}
