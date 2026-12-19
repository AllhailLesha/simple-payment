package ledger_transport_http

import (
	core_domain "simple-payment/internal/core/domain"
	"time"
	"uuid"
)

type DTOLedgerEntryResponse struct {
	Id            uuid.UUID `json:"id"`
	TransactionId uuid.UUID `json:"transaction_id"`
	WalletId      uuid.UUID `json:"wallet_id"`
	Amount        int64     `json:"amount"`
	CreatedAt     time.Time `json:"created_at"`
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
