package wallets_postgres_repository

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	core_errors "simple-payment/internal/core/errros"
	"uuid"
)

func (r *WalletRepository) GetWallets(
	ctx context.Context,
	userId *uuid.UUID,
	pagination core_domain.Pagination,
) ([]core_domain.Wallet, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT *
	FROM payment.wallets
	WHERE user_id=$1
	ORDER BY created_at ASC
	LIMIT $2
	OFFSET $3
	`

	rows, err := r.pool.Query(ctx, query, userId, pagination.Limit, pagination.Offset)

	if err != nil {
		return nil, fmt.Errorf(
			"failed get wallets by user_id from repository: %w",
			err,
		)
	}

	var walletModels []WalletModel

	for rows.Next() {
		var walletModel WalletModel
		if err := walletModel.Scan(rows); err != nil {
			return nil, fmt.Errorf(
				"failed scan wallet model: %w",
				err,
			)
		}
		walletModels = append(walletModels, walletModel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"next rows: %w",
			err,
		)
	}

	if len(walletModels) == 0 {
		return nil, fmt.Errorf(
			"user with id=%v doesn't have wallet: %w",
			*userId,
			core_errors.ErrNotFound,
		)
	}

	walletDomains := modelsToDomains(walletModels)

	return walletDomains, nil
}
