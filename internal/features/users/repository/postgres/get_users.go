package users_postgres_repository

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
)

func (r *UsersRepository) GetUsers(
	ctx context.Context,
	pagination core_domain.Pagination,
) ([]core_domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT id, version, name, created_at
	FROM payment.users
	ORDER BY created_at ASC
	LIMIT $1
	OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, pagination.Limit, pagination.Offset)

	if err != nil {
		return nil, fmt.Errorf(
			"failed get users from repository: %w",
			err,
		)
	}
	defer rows.Close()

	var userModels []UserModel

	for rows.Next() {
		var userModel UserModel
		if err := userModel.Scan(rows); err != nil {
			return nil, fmt.Errorf(
				"failed scan users: %w",
				err,
			)
		}
		userModels = append(userModels, userModel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"next rows: %w",
			err,
		)
	}

	userDomains := modelsToDomain(userModels)

	return userDomains, nil
}
