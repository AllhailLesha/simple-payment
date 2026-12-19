package ledger_postgres_repository

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	"strings"
	"uuid"
)

func (r *LedgerRepository) GetLedgerEntries(
	ctx context.Context,
	walletId *uuid.UUID,
	transactionId *uuid.UUID,
	pagination core_domain.Pagination,
) ([]core_domain.LedgerEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	SELECT *
	FROM payment.ledger_entries
	`

	args := []any{}
	conditions := []string{}

	if transactionId != nil {
		conditions = append(conditions, fmt.Sprintf("transaction_id=$%d", len(args)+1))
		args = append(args, transactionId)
	}

	if walletId != nil {
		conditions = append(conditions, fmt.Sprintf("wallet_id=$%d", len(args)+1))
		args = append(args, walletId)
	}

	if len(args) > 0 {
		query += "\nWHERE " + strings.Join(conditions, " AND ")
	}

	query += `\nORDER BY created_at DESC \nLIMIT $2 OFFSET $3`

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
