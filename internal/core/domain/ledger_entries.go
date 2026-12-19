package core_domain

import (
	"time"
	"uuid"
)

type LedgerEntries struct {
	Id            uuid.UUID
	TransactionId uuid.UUID
	WalletId      uuid.UUID
	Amount        int64
	CreatedAt     time.Time
}

func NewLedgerEntries(
	transactionId uuid.UUID,
	walletId uuid.UUID,
	amount int64,
) *LedgerEntries {
	var (
		id        = uuid.New()
		createdAt = time.Now()
	)

	return &LedgerEntries{
		Id:            id,
		TransactionId: transactionId,
		WalletId:      walletId,
		Amount:        amount,
		CreatedAt:     createdAt,
	}
}
