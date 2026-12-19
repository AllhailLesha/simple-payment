package ledger_postgres_repository

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	"uuid"
)

func (r *LedgerRepository) GetLedgerEntries(
	ctx context.Context,
	walletId *uuid.UUID,
	pagination core_domain.Pagination,
) ([]core_domain.LedgerEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT *
	FROM payment.ledger_entries
	WHERE wallet_id=$1
	ORDER BY created_at
	LIMIT $2 OFFSET $3
	`

	rows, err := r.pool.Query(ctx, query, walletId, pagination.Limit, pagination.Offset)

	if err != nil {
		return nil, fmt.Errorf(
			"failed get ledger entries by wallet_id=%v: %w",
			walletId,
			err,
		)
	}

	var ledgerEntriesModels []LedgerEntryModel

	for rows.Next() {
		var ledgerEntryModel LedgerEntryModel
		if err := ledgerEntryModel.Scan(rows); err != nil {
			return nil, fmt.Errorf(
				"failed scan ledger entries model: %w",
				err,
			)
		}

		ledgerEntriesModels = append(ledgerEntriesModels, ledgerEntryModel)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"next rows: %w",
			err,
		)
	}

	ledgerDomains := modelsToDomains(ledgerEntriesModels)

	return ledgerDomains, nil
}
