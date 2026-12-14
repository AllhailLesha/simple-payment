package users_service

import (
	"context"
	"fmt"
	"uuid"
)

func (s *UsersService) DeleteUser(
	ctx context.Context,
	id uuid.UUID,
) error {
	if err := s.userRepository.DeleteUser(ctx, id); err != nil {
		return fmt.Errorf("delete user from repository: %w", err)
	}

	return nil
}
