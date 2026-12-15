package wallets_postgres_repository

import (
	"context"
	"fmt"
	core_errors "simple-payment/internal/core/errros"
	"uuid"
)

func (r *WalletRepository) DeleteWallet(
	ctx context.Context,
	id uuid.UUID,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	DELETE FROM payment.wallets
	WHERE id=$1
	`

	cmdTag, err := r.pool.Exec(ctx, query, id)

	if err != nil {
		return fmt.Errorf(
			"failed delete wallet with id=%v : %w",
			id,
			err,
		)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf(
			"wallet with id=%v: %w",
			id,
			core_errors.ErrNotFound,
		)
	}

	return nil
}
