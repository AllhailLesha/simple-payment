package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"
)

func (r *UsersRepository) PatchUser(
	ctx context.Context,
	user core_domain.User,
) (core_domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	UPDATE payment.users
	SET 
		name=$1,
		version=version+1
	WHERE id=$2 AND version=$3
	RETURNING id, version, name, created_at;
	`

	row := r.pool.QueryRow(ctx, query, user.Name, user.Id, user.Version)

	var userModel UserModel

	err := row.Scan(
		&userModel.Id,
		&userModel.Version,
		&userModel.Name,
		&userModel.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return core_domain.User{}, fmt.Errorf(
				"No user with id=$v. Concurrently access: %w",
				err,
			)
		}

		return core_domain.User{}, fmt.Errorf("scan error: %w", err)
	}

	userDomain := modelToDomain(userModel)

	return userDomain, nil
}
