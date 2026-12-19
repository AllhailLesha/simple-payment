package transactions_service

import (
	"context"
	core_domain "simple-payment/internal/core/domain"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"
	"uuid"
)

type TransactionService struct {
	transactionRepository TransactionRepository
}

func NewTransactionService(transactionRepository TransactionRepository) *TransactionService {
	return &TransactionService{
		transactionRepository: transactionRepository,
	}
}

func (s *TransactionService) GetPostgresPool() core_postgres_pool.Pool {
	return s.transactionRepository.GetPostgresPool()
}

type TransactionRepository interface {
	CreateTransaction(
		ctx context.Context,
		tx core_postgres_pool.Tx,
		transaction core_domain.Transaction,
		ledgerEntriesFrom *core_domain.LedgerEntries,
		ledgerEntriesTo *core_domain.LedgerEntries,
		walletSenderVersion int64,
		walletReceiverVersion int64,
	) (core_domain.Transaction, error)

	GetPostgresPool() core_postgres_pool.Pool

	GetWalletForTransaction(
		ctx context.Context,
		tx core_postgres_pool.Tx,
		walleId uuid.UUID,
	) (core_domain.WalletForTransaction, error)

	GetTransactions(
		ctx context.Context,
		id uuid.UUID,
	) (core_domain.Transaction, error)
}
