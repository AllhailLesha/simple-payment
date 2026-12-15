package wallets_postgres_repository

import core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"

type WalletRepository struct {
	pool core_postgres_pool.Pool
}

func NewWalletRepository(p core_postgres_pool.Pool) *WalletRepository {
	return &WalletRepository{
		pool: p,
	}
}
