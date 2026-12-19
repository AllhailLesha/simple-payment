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

func (r *TransactonsRepository) GetWalletForTransaction(
	ctx context.Context,
	tx core_postgres_pool.Tx,
	walletId uuid.UUID,
) (core_domain.WalletForTransaction, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT version, balance
	FROM payment.wallets
	WHERE id=$1
	FOR UPDATE
	`

	row := tx.QueryRow(ctx, query, walletId)

	var walletModel WalletModel

	if err := walletModel.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return core_domain.WalletForTransaction{}, fmt.Errorf(
				"wallet with id=%v: not exist: %v:%w",
				walletId,
				err,
				core_errors.ErrNotFound,
			)
		}
		return core_domain.WalletForTransaction{}, fmt.Errorf(
			"failed scan wallet with id=%v: %w",
			walletId,
			err,
		)
	}

	walletDomain := walletModelToDomain(&walletModel)

	return walletDomain, nil
}
