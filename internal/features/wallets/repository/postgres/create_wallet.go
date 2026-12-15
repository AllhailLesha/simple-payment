package wallets_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	core_errors "simple-payment/internal/core/errros"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"
)

func (r *WalletRepository) CreateWallet(
	ctx context.Context,
	wallet core_domain.Wallet,
) (core_domain.Wallet, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	INSERT INTO payment.wallets
	(id, version, name, balance, currency, status, created_at, updated_at, user_id)
	VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9)
	RETURNING id, version, name, balance, currency, status, created_at, updated_at, user_id;
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		wallet.Id,
		wallet.Version,
		wallet.Name,
		wallet.Balance,
		wallet.Currency,
		wallet.Status,
		wallet.CreatedAt,
		wallet.UpdatedAt,
		wallet.UserId,
	)

	var walletModel WalletModel

	if err := walletModel.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrViolatesForeignKey) {
			return core_domain.Wallet{}, fmt.Errorf(
				"%v user with id=%v: %w",
				err,
				wallet.UserId,
				core_errors.ErrNotFound,
			)
		}
		return core_domain.Wallet{}, fmt.Errorf("save wallet: %w", err)
	}

	walletDomain := modelToDomain(walletModel)

	return walletDomain, nil
}
