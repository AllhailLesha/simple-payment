package transactions_postgres_repository

import (
	core_domain "simple-payment/internal/core/domain"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"
	"time"
	"uuid"
)

type TransactionModel struct {
	Id             uuid.UUID
	Title          string
	IdempotencyKey uuid.UUID
	CreatedAt      time.Time
}

func (m *TransactionModel) Scan(row core_postgres_pool.Row) error {
	return row.Scan(
		&m.Id,
		&m.Title,
		&m.IdempotencyKey,
		&m.CreatedAt,
	)
}

func modelToDomain(m TransactionModel) core_domain.Transaction {
	return core_domain.Transaction{
		Id:             m.Id,
		Title:          m.Title,
		IdempotencyKey: m.IdempotencyKey,
		CreatedAt:      m.CreatedAt,
	}
}

func modelsToDomain(models []TransactionModel) []core_domain.Transaction {
	var transactionDomains []core_domain.Transaction

	for _, m := range models {
		domain := modelToDomain(m)
		transactionDomains = append(transactionDomains, domain)
	}

	return transactionDomains
}

type WalletModel struct {
	Version int64
	Balance int64
}

func (m *WalletModel) Scan(row core_postgres_pool.Row) error {
	return row.Scan(
		&m.Version,
		&m.Balance,
	)
}

func walletModelToDomain(m *WalletModel) core_domain.WalletForTransaction {
	return core_domain.WalletForTransaction{
		Version: m.Version,
		Balance: m.Balance,
	}
}
