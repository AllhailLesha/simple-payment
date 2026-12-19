package transactions_postgres_repository

import core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"

type TransactonsRepository struct {
	pool core_postgres_pool.Pool
}

func NewTransactionsRepository(pool core_postgres_pool.Pool) *TransactonsRepository {
	return &TransactonsRepository{
		pool: pool,
	}
}

func (t *TransactonsRepository) GetPostgresPool() core_postgres_pool.Pool {
	return t.pool
}
