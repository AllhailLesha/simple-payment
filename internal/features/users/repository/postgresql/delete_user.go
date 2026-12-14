package users_postgres_repository

import (
	"context"
	"fmt"
	core_errors "simple-payment/internal/core/errros"
	"uuid"
)

func (r *UsersRepository) DeleteUser(
	ctx context.Context,
	id uuid.UUID,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	DELETE FROM payment.users
	WHERE id=$1
	`

	cmdTag, err := r.pool.Exec(ctx, query, id)

	if err != nil {
		return fmt.Errorf("exec query: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf(
			"user with id='%v' not found: %w",
			id,
			core_errors.ErrNotFound,
		)
	}

	return nil
}
