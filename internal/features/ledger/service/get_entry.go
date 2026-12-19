package ledger_service

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	"uuid"
)

func (s *LedgerService) GetLedgerEntry(
	ctx context.Context,
	id uuid.UUID,
) (core_domain.LedgerEntry, error) {
	ledgerEntryDomain, err := s.ledgerRepository.GetLedgerEntry(ctx, id)

	if err != nil {
		return core_domain.LedgerEntry{}, fmt.Errorf(
			"get ledger entry from repository: %w",
			err,
		)
	}

	return ledgerEntryDomain, nil
}
