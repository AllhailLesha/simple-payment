package users_postgres_repository

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
)

func (r *UsersRepository) CreateUser(
	ctx context.Context,
	user core_domain.User,
) (core_domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	INSERT INTO payment.users (id, version, name, created_at)
	VALUES($1, $2, $3, $4)
	RETURNING id, version, name, created_at;
	`

	row := r.pool.QueryRow(ctx, query, user.Id, user.Version, user.Name, user.CreatedAt)

	var userModel UserModel

	if err := userModel.Scan(row); err != nil {
		return core_domain.User{}, fmt.Errorf("scan user: %w", err)
	}

	userDomain := modelToDomain(userModel)

	return userDomain, nil
}
