package core_http_types

import (
	"uuid"
)

type LedgerEntries struct {
	WalletId uuid.UUID `json:"wallet_id" validate:"required"`
	Amount   int64     `json:"amount" validate:"required,ne=0"`
}
