package transactions_postgres_repository

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
)

func (r *TransactonsRepository) GetTransactions(
	ctx context.Context,
	pagination core_domain.Pagination,
) ([]core_domain.Transaction, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT *
	FROM payment.transactions
	ORDER BY created_at DESC
	LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, pagination.Limit, pagination.Offset)

	if err != nil {
		return nil, fmt.Errorf(
			"failed get transactions: %w",
			err,
		)
	}

	var transactionModels []TransactionModel

	for rows.Next() {
		var transactionModel TransactionModel

		if err := transactionModel.Scan(rows); err != nil {
			return nil, fmt.Errorf(
				"failed scan transaction model: %w",
				err,
			)
		}

		transactionModels = append(transactionModels, transactionModel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"next rows: %w",
			err,
		)
	}

	transactionDomains := modelsToDomain(transactionModels)

	return transactionDomains, nil
}
