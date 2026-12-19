package wallets_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	core_errors "simple-payment/internal/core/errros"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"
)

func (r *WalletRepository) PatchWallet(
	ctx context.Context,
	wallet core_domain.Wallet,
) (core_domain.Wallet, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	UPDATE payment.wallets
	SET
		version=version+1,
		name=$1,
		balance=$2,
		currency=$3,
		status=$4
	WHERE id=$5 AND version=$6
	RETURNING
		id,
		version,
		name,
		balance,
		currency,
		status,
		created_at,
		updated_at,
		user_id;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		wallet.Name,
		wallet.Balance,
		wallet.Currency,
		wallet.Status,
		wallet.Id,
		wallet.Version,
	)

	var walletModel WalletModel

	if err := walletModel.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return core_domain.Wallet{}, fmt.Errorf(
				"No wallet with id=%v. Concurrently access: %v: %w",
				wallet.Id,
				err,
				core_errors.ErrConflict,
			)
		}

		return core_domain.Wallet{}, fmt.Errorf("scan error: %w", err)
	}

	walletDomain := modelToDomain(walletModel)

	return walletDomain, nil
}
