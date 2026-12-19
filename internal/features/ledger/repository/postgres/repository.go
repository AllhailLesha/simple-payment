package ledger_postgres_repository

import core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"

type LedgerRepository struct {
	pool core_postgres_pool.Pool
}

func NewLedgerRepository(p core_postgres_pool.Pool) *LedgerRepository {
	return &LedgerRepository{
		pool: p,
	}
}
