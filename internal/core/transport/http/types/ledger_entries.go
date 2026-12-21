package core_http_types

import (
	"uuid"
)

type LedgerEntry struct {
	WalletId uuid.UUID `json:"wallet_id" validate:"required" example:"9c7a2c4b-54c4-437e-ba79-a11e0cb164c0"`
	Amount   int64     `json:"amount" validate:"required,ne=0" example:"500"`
}
