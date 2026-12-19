package transactions_service

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	"uuid"
)

func (s *TransactionService) GetTransactions(
	ctx context.Context,
	id uuid.UUID,
) (core_domain.Transaction, error) {
	transactionDomain, err := s.transactionRepository.GetTransactions(ctx, id)

	if err != nil {
		return core_domain.Transaction{}, fmt.Errorf(
			"get transactions from repository: %w",
			err,
		)
	}

	return transactionDomain, nil
}
