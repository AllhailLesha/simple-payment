package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	core_errors "simple-payment/internal/core/errros"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"
	"uuid"
)

func (r *UsersRepository) GetUser(
	ctx context.Context,
	id uuid.UUID,
) (core_domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT id, version, name, created_at
	FROM payment.users
	WHERE id=$1
	`

	row := r.pool.QueryRow(ctx, query, id)

	var userModel UserModel
	if err := userModel.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return core_domain.User{}, fmt.Errorf(
				"user with id=%v: %w",
				id,
				core_errors.ErrNotFound,
			)
		}
		return core_domain.User{}, fmt.Errorf(
			"failed scan user: %w",
			err,
		)
	}

	userDomain := modelToDomain(userModel)

	return userDomain, nil
}
