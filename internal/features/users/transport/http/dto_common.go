package users_transport_http

import (
	core_domain "simple-payment/internal/core/domain"
	"time"
	"uuid"
)

type UserDTOResponse struct {
	Id       uuid.UUID `json:"id"`
	Version  int64     `json:"version"`
	Name     string    `json:"name"`
	CreateAt time.Time `json:"create_at"`
}

func UserDTOResponseFromDomain(userDomain core_domain.User) UserDTOResponse {
	return UserDTOResponse{
		Id:       userDomain.Id,
		Version:  userDomain.Version,
		Name:     userDomain.Name,
		CreateAt: userDomain.CreatedAt,
	}
}

func UserDTOResponseFromDomains(userDomains []core_domain.User) []UserDTOResponse {
	var userDTOResponse []UserDTOResponse
	for _, u := range userDomains {
		userDTOResponse = append(userDTOResponse, UserDTOResponseFromDomain(u))
	}

	return userDTOResponse
}
