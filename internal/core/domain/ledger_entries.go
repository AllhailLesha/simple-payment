package core_domain

import (
	"time"
	"uuid"
)

type LedgerEntry struct {
	Id            uuid.UUID
	TransactionId uuid.UUID
	WalletId      uuid.UUID
	Amount        int64
	CreatedAt     time.Time
}

func NewLedgerEntry(
	transactionId uuid.UUID,
	walletId uuid.UUID,
	amount int64,
) *LedgerEntry {
	var (
		id        = uuid.New()
		createdAt = time.Now()
	)

	return &LedgerEntry{
		Id:            id,
		TransactionId: transactionId,
		WalletId:      walletId,
		Amount:        amount,
		CreatedAt:     createdAt,
	}
}
