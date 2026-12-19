package transactions_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	core_errors "simple-payment/internal/core/errros"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"
)

func (r *TransactonsRepository) CreateTransaction(
	ctx context.Context,
	tx core_postgres_pool.Tx,
	transaction core_domain.Transaction,
	ledgerEntryFrom *core_domain.LedgerEntry,
	ledgerEntryTo *core_domain.LedgerEntry,
	walletSenderVersion int64,
	walletReceiverVersion int64,
) (core_domain.Transaction, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	transactionAmount := ledgerEntryTo.Amount

	query := `
	INSERT INTO payment.transactions
	(id, title, idempotency_key, created_at)
	VALUES ($1, $2, $3, $4)
	ON CONFLICT (idempotency_key) DO NOTHING
	RETURNING id, title, idempotency_key, created_at;
	`

	row := tx.QueryRow(ctx, query, transaction.Id, transaction.Title, transaction.IdempotencyKey, transaction.CreatedAt)

	var transactionModel TransactionModel

	if err := transactionModel.Scan(row); err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return core_domain.Transaction{}, fmt.Errorf(
				"Transaction already exists: %v:%w",
				err,
				core_errors.ErrConflict,
			)
		}

		return core_domain.Transaction{}, fmt.Errorf(
			"scan error: %w",
			err,
		)
	}

	insertEntries := `
	INSERT INTO payment.ledger_entries (id, transaction_id, wallet_id, amount, created_at)
	VALUES($1, $2, $3, $4, $5), ($6, $7, $8, $9, $10)
	`

	if _, err := tx.Exec(
		ctx,
		insertEntries,
		ledgerEntryFrom.Id,
		ledgerEntryFrom.TransactionId,
		ledgerEntryFrom.WalletId,
		ledgerEntryFrom.Amount,
		ledgerEntryFrom.CreatedAt,
		ledgerEntryTo.Id,
		ledgerEntryTo.TransactionId,
		ledgerEntryTo.WalletId,
		ledgerEntryTo.Amount,
		ledgerEntryTo.CreatedAt,
	); err != nil {
		return core_domain.Transaction{}, fmt.Errorf(
			"failed write ledger entries: %w",
			err,
		)
	}

	updateSenderWallet := `
	UPDATE payment.wallets
	SET
		balance=balance-$1,
		version=version+1
	WHERE id=$2 AND version=$3
	`

	senderTag, err := tx.Exec(ctx, updateSenderWallet, transactionAmount, ledgerEntryFrom.WalletId, walletSenderVersion)

	if err != nil {
		return core_domain.Transaction{}, fmt.Errorf(
			"unsuccessful charge: %v:%w",
			err,
			core_errors.ErrConflict,
		)
	}

	if senderTag.RowsAffected() == 0 {
		return core_domain.Transaction{}, fmt.Errorf(
			"wallet with id=%v not found or version conflict: %w",
			ledgerEntryFrom.WalletId,
			core_errors.ErrConflict,
		)
	}

	updateReceiverWallet := `
	UPDATE payment.wallets
	SET
		balance=balance+$1,
		version=version+1
	WHERE id=$2 AND version=$3
	`
	receiverTag, err := tx.Exec(ctx, updateReceiverWallet, transactionAmount, ledgerEntryTo.WalletId, walletReceiverVersion)
	if err != nil {
		return core_domain.Transaction{}, fmt.Errorf(
			"unsuccessful top-up: %v: %w",
			err,
			core_errors.ErrConflict,
		)
	}

	if receiverTag.RowsAffected() == 0 {
		return core_domain.Transaction{}, fmt.Errorf(
			"wallet with id=%v not found or version conflict: %w",
			ledgerEntryTo.WalletId,
			core_errors.ErrConflict,
		)
	}

	transactionDomain := modelToDomain(transactionModel)

	return transactionDomain, nil

}
