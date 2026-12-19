package transactions_service

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
)

func (s *TransactionService) GetTransactions(
	ctx context.Context,
	limit *int,
	offset *int,
) ([]core_domain.Transaction, error) {
	pagination := core_domain.NewPagination(limit, offset)

	if err := pagination.Validate(); err != nil {
		return nil, fmt.Errorf(
			"validate pagination: %w",
			err,
		)
	}

	transactionDomains, err := s.transactionRepository.GetTransactions(ctx, pagination)

	if err != nil {
		return nil, fmt.Errorf(
			"get transactions: %w",
			err,
		)
	}

	return transactionDomains, nil
}
