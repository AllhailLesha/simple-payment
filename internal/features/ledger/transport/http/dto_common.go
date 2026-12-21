package ledger_transport_http

import (
	core_domain "simple-payment/internal/core/domain"
	"time"
	"uuid"
)

type DTOLedgerEntryResponse struct {
	Id             uuid.UUID `json:"id" example:"9c7a2c4b-54c4-437e-ba79-a11e0cb164c0"`
	TransactionId  uuid.UUID `json:"transaction_id" example:"f47ac10b-58cc-4372-a567-0e02b2c3d479"`
	WalletId       uuid.UUID `json:"wallet_id" example:"7d8e9f0a-1b2c-3d4e-5f6a-7b8c9d0e1f2a"`
	Amount         int64     `json:"amount" example:"1000"`
	CreatedAt      time.Time `json:"created_at" example:"2026-12-21T20:00:00Z"`
}

func NewDTOLedgerEntyResponseFromDomain(d core_domain.LedgerEntry) DTOLedgerEntryResponse {
	return DTOLedgerEntryResponse{
		Id:            d.Id,
		TransactionId: d.TransactionId,
		WalletId:      d.WalletId,
		Amount:        d.Amount,
		CreatedAt:     d.CreatedAt,
	}
}

func NewDTOLedgerEntriesResonseFromDomains(domains []core_domain.LedgerEntry) []DTOLedgerEntryResponse {
	var entries []DTOLedgerEntryResponse

	for _, d := range domains {
		entry := NewDTOLedgerEntyResponseFromDomain(d)
		entries = append(entries, entry)
	}

	return entries
}
