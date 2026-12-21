package wallets_transport_http

import (
	core_domain "simple-payment/internal/core/domain"
	"time"
	"uuid"
)

type WalletDTOResponse struct {
	Id        uuid.UUID  `json:"id" example:"7d8e9f0a-1b2c-3d4e-5f6a-7b8c9d0e1f2a"`
	Version   int64      `json:"version" example:"1"`
	Name      string     `json:"name" example:"Main Wallet"`
	Balance   int64      `json:"balance" example:"5000"`
	Currency  string     `json:"currency" example:"RUB"`
	Status    string     `json:"status" example:"active"`
	CreatedAt time.Time  `json:"created_at" example:"2026-12-21T20:00:00Z"`
	UpdatedAt *time.Time `json:"updated_at" example:"2026-12-21T20:05:00Z"`
	UserId    uuid.UUID  `json:"user_id" example:"c9d8e7f6-a5b4-4321-8765-0e9d8c7b6a54"`
}

func NewWalletDTOResponse(walletDomain core_domain.Wallet) WalletDTOResponse {
	return WalletDTOResponse{
		Id:        walletDomain.Id,
		Version:   walletDomain.Version,
		Name:      *walletDomain.Name,
		Balance:   walletDomain.Balance,
		Currency:  *walletDomain.Currency,
		Status:    string(walletDomain.Status),
		CreatedAt: walletDomain.CreatedAt,
		UpdatedAt: walletDomain.UpdatedAt,
		UserId:    walletDomain.UserId,
	}
}

func NewWalletsDTOResponse(walletDomain []core_domain.Wallet) []WalletDTOResponse {
	var walletsDTOResponse []WalletDTOResponse

	for _, w := range walletDomain {
		walletDTOResponse := NewWalletDTOResponse(w)
		walletsDTOResponse = append(walletsDTOResponse, walletDTOResponse)
	}

	return walletsDTOResponse
}
