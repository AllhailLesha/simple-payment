package wallets_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	core_errors "simple-payment/internal/core/errros"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"
	"uuid"
)

func (r *WalletRepository) GetWallet(
	ctx context.Context,
	id uuid.UUID,
) (core_domain.Wallet, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT *
	FROM payment.wallets
	WHERE id=$1
	`

	row := r.pool.QueryRow(ctx, query, id)

	var walletModel WalletModel

	if err := walletModel.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return core_domain.Wallet{}, fmt.Errorf(
				"wallet with id=%v doesn't exists: %w",
				id,
				core_errors.ErrNotFound,
			)
		}

		return core_domain.Wallet{}, fmt.Errorf(
			"scan wallet model error: %w",
			err,
		)
	}

	walletDomain := modelToDomain(walletModel)

	return walletDomain, nil
}
