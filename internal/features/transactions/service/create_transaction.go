package transactions_service

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	core_errors "simple-payment/internal/core/errros"
	core_http_types "simple-payment/internal/core/transport/http/types"
	"uuid"
)

func (s *TransactionService) CreateTransaction(
	ctx context.Context,
	title *string,
	idempotencyKey uuid.UUID,
	entries []core_http_types.LedgerEntries,
) (core_domain.Transaction, error) {
	transaction := core_domain.NewTransaction(title, idempotencyKey)

	// Валидация транзакции
	if err := transaction.Validate(); err != nil {
		return core_domain.Transaction{}, fmt.Errorf(
			"transaction validate: %w",
			err,
		)
	}

	// Валидация Ledger entries:
	// - Проверка валидности запроса
	// - Проверка суммы перевода
	if len(entries) != 2 {
		return core_domain.Transaction{}, fmt.Errorf(
			"For correct transaction must be two ledger entries: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	var (
		senderLedgerEntries   *core_domain.LedgerEntries
		receiverLedgerEntries *core_domain.LedgerEntries
	)

	for _, e := range entries {
		if e.Amount < 0 {
			if senderLedgerEntries == nil {
				senderLedgerEntries = core_domain.NewLedgerEntries(transaction.Id, e.WalletId, e.Amount)
			} else {
				return core_domain.Transaction{}, fmt.Errorf(
					"two field `amount` can't be negative: %w",
					core_errors.ErrInvalidArgument,
				)
			}
		} else if e.Amount > 0 {
			if receiverLedgerEntries == nil {
				receiverLedgerEntries = core_domain.NewLedgerEntries(transaction.Id, e.WalletId, e.Amount)
			} else {
				return core_domain.Transaction{}, fmt.Errorf(
					"two field `amount` can't be positive: %w",
					core_errors.ErrInvalidArgument,
				)
			}
		} else {
			return core_domain.Transaction{}, fmt.Errorf(
				"filed `amount` can't be zero: %w",
				core_errors.ErrInvalidArgument,
			)
		}
	}

	// Начало Транзакции в БД
	tx, err := s.transactionRepository.GetPostgresPool().Begin(ctx)

	if err != nil {
		return core_domain.Transaction{}, fmt.Errorf(
			"Start transaction: %w",
			err,
		)
	}
	defer tx.Rollback(ctx)

	// Проверка баланса счета, откуда списываем деньги
	walletSender, err := s.transactionRepository.GetWalletForTransaction(
		ctx,
		tx,
		senderLedgerEntries.WalletId,
	)

	if err != nil {
		return core_domain.Transaction{}, fmt.Errorf(
			"get wallet sender balance: %w",
			err,
		)
	}

	if walletSender.Balance < senderLedgerEntries.Amount {
		return core_domain.Transaction{}, fmt.Errorf(
			"Sender balance=%d, transfer amount=%d: %w ",
			walletSender.Balance,
			senderLedgerEntries.Amount,
			core_errors.ErrConflict,
		)
	}

	if senderLedgerEntries.Amount+receiverLedgerEntries.Amount != 0 {
		return core_domain.Transaction{}, fmt.Errorf(
			"transfer amount must equals = 0: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	walletReceiver, err := s.transactionRepository.GetWalletForTransaction(ctx, tx, receiverLedgerEntries.WalletId)

	if err != nil {
		return core_domain.Transaction{}, fmt.Errorf(
			"get receiver wallet: %w",
			err,
		)
	}

	transactionDomain, err := s.transactionRepository.CreateTransaction(
		ctx,
		tx,
		transaction,
		senderLedgerEntries,
		receiverLedgerEntries,
		walletSender.Version,
		walletReceiver.Version,
	)

	if err != nil {
		return core_domain.Transaction{}, fmt.Errorf(
			"Create transaction: %w",
			err,
		)
	}

	if err := tx.Commit(ctx); err != nil {
		return core_domain.Transaction{}, fmt.Errorf(
			"failed commit transaction: %w",
			err,
		)
	}

	return transactionDomain, nil

}
