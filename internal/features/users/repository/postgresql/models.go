package users_postgres_repository

import (
	core_domain "simple-payment/internal/core/domain"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"
	"time"
	"uuid"
)

type UserModel struct {
	Id        uuid.UUID
	Version   int64
	Name      string
	CreatedAt time.Time
}

func (u *UserModel) Scan(row core_postgres_pool.Row) error {
	return row.Scan(
		&u.Id,
		&u.Version,
		&u.Name,
		&u.CreatedAt,
	)
}

func modelToDomain(userModel UserModel) core_domain.User {
	return core_domain.User{
		Id:        userModel.Id,
		Version:   userModel.Version,
		Name:      userModel.Name,
		CreatedAt: userModel.CreatedAt,
	}
}

func modelsToDomain(userModels []UserModel) []core_domain.User {
	var userDomains []core_domain.User
	for _, u := range userModels {
		userDomain := modelToDomain(u)
		userDomains = append(userDomains, userDomain)
	}

	return userDomains
}
