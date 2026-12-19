package ledger_service

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	core_errors "simple-payment/internal/core/errros"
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

	if walletId == nil {
		return nil, fmt.Errorf(
			"for getting ledger entries by wallet_id, wallet_id can't be NULL: %w",
			core_errors.ErrInvalidArgument,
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
