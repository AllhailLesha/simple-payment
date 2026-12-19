package ledger_postgres_repository

import (
	core_domain "simple-payment/internal/core/domain"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"
	"time"
	"uuid"
)

type LedgerEntryModel struct {
	Id            uuid.UUID
	TransactionId uuid.UUID
	WalletId      uuid.UUID
	Amount        int64
	CreatedAt     time.Time
}

func (m *LedgerEntryModel) modelToDomain() core_domain.LedgerEntry {
	return core_domain.LedgerEntry{
		Id:            m.Id,
		TransactionId: m.TransactionId,
		WalletId:      m.WalletId,
		Amount:        m.Amount,
		CreatedAt:     m.CreatedAt,
	}
}

func (m *LedgerEntryModel) Scan(row core_postgres_pool.Row) error {
	return row.Scan(
		&m.Id,
		&m.TransactionId,
		&m.WalletId,
		&m.Amount,
		&m.CreatedAt,
	)
}

func modelsToDomains(models []LedgerEntryModel) []core_domain.LedgerEntry {
	var entries []core_domain.LedgerEntry

	for _, m := range models {
		entry := m.modelToDomain()
		entries = append(entries, entry)
	}

	return entries
}
