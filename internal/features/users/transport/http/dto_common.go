package users_transport_http

import (
	core_domain "simple-payment/internal/core/domain"
	"time"
	"uuid"
)

type UserDTOResponse struct {
	Id        uuid.UUID `json:"id" example:"9c7a2c4b-54c4-437e-ba79-a11e0cb164c0"`
	Version   int64     `json:"version" example:"1"`
	Name      string    `json:"name" example:"Bob"`
	CreatedAt time.Time `json:"created_at" example:"2026-12-18T20:17:14.531749Z"`
}

func UserDTOResponseFromDomain(userDomain core_domain.User) UserDTOResponse {
	return UserDTOResponse{
		Id:        userDomain.Id,
		Version:   userDomain.Version,
		Name:      userDomain.Name,
		CreatedAt: userDomain.CreatedAt,
	}
}

func UserDTOResponseFromDomains(userDomains []core_domain.User) []UserDTOResponse {
	var userDTOResponse []UserDTOResponse
	for _, u := range userDomains {
		userDTOResponse = append(userDTOResponse, UserDTOResponseFromDomain(u))
	}

	return userDTOResponse
}
