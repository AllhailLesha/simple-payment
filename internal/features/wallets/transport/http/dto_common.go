package wallets_transport_http

import (
	core_domain "simple-payment/internal/core/domain"
	"time"
	"uuid"
)

type WalletDTOResponse struct {
	Id        uuid.UUID  `json:"id"`
	Version   int64      `json:"version"`
	Name      string     `json:"name"`
	Balance   int64      `json:"balance"`
	Currency  string     `json:"currency"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
	UserId    uuid.UUID  `json:"user_id"`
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
