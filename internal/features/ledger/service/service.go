package ledger_service

import (
	"context"
	core_domain "simple-payment/internal/core/domain"
	"uuid"
)

type LedgerService struct {
	ledgerRepository LedgerRepository
}

func NewLedgerService(r LedgerRepository) *LedgerService {
	return &LedgerService{
		ledgerRepository: r,
	}
}

type LedgerRepository interface {
	GetLedgerEntries(
		ctx context.Context,
		walletId *uuid.UUID,
		transactionId *uuid.UUID,
		pagination core_domain.Pagination,
	) ([]core_domain.LedgerEntry, error)

	GetLedgerEntry(
		ctx context.Context,
		id uuid.UUID,
	) (core_domain.LedgerEntry, error)
}
