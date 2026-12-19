package ledger_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	core_errors "simple-payment/internal/core/errros"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"
	"uuid"
)

func (r *LedgerRepository) GetLedgerEntry(
	ctx context.Context,
	id uuid.UUID,
) (core_domain.LedgerEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT *
	FROM payment.ledger_entries
	WHERE id=$1
	`

	row := r.pool.QueryRow(ctx, query, id)

	var ledgerEntryModel LedgerEntryModel

	if err := ledgerEntryModel.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return core_domain.LedgerEntry{}, fmt.Errorf(
				"No ledger entry with id=%d : %v:%w",
				id,
				err,
				core_errors.ErrNotFound,
			)
		}

		return core_domain.LedgerEntry{}, fmt.Errorf(
			"failed scan: %w",
			err,
		)
	}

	ledgerEntryDomain := ledgerEntryModel.modelToDomain()

	return ledgerEntryDomain, nil
}
