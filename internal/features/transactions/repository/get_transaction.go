package transactions_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	core_errors "simple-payment/internal/core/errros"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"
	"uuid"
)

func (r *TransactonsRepository) GetTransactions(
	ctx context.Context,
	id uuid.UUID,
) (core_domain.Transaction, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT *
	FROM payment.transactions
	WHERE id=$1
	`

	row := r.pool.QueryRow(ctx, query, id)

	var transactionModel TransactionModel

	if err := transactionModel.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return core_domain.Transaction{}, fmt.Errorf(
				"transaction with id=%v: %v: %w",
				id,
				err,
				core_errors.ErrNotFound,
			)
		}

		return core_domain.Transaction{}, fmt.Errorf(
			"failed scan: %w",
			err,
		)
	}

	transactionDomain := modelToDomain(transactionModel)

	return transactionDomain, nil
}
