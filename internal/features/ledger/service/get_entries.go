package ledger_service

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	"uuid"
)

func (s *LedgerService) GetLedgerEntries(
	ctx context.Context,
	walletId *uuid.UUID,
	transactionId *uuid.UUID,
	limit *int,
	offset *int,
) ([]core_domain.LedgerEntry, error) {
	pagination := core_domain.NewPagination(limit, offset)

	if err := pagination.Validate(); err != nil {
		return nil, fmt.Errorf(
			"validate pagination: %w",
			err,
		)
	}

	ledgerEntries, err := s.ledgerRepository.GetLedgerEntries(
		ctx, walletId, transactionId, pagination,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"get ledger entries from repository: %w",
			err,
		)
	}

	return ledgerEntries, nil
}
