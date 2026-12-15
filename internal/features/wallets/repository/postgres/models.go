package wallets_postgres_repository

import (
	core_domain "simple-payment/internal/core/domain"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"
	"time"
	"uuid"
)

type WalletModel struct {
	Id        uuid.UUID
	Version   int64
	Name      string
	Balance   int64
	Currency  string
	Status    core_domain.WalletStatus
	CreatedAt time.Time
	UpdatedAt *time.Time
	UserId    uuid.UUID
}

func (w *WalletModel) Scan(row core_postgres_pool.Row) error {
	return row.Scan(
		&w.Id,
		&w.Version,
		&w.Name,
		&w.Balance,
		&w.Currency,
		&w.Status,
		&w.CreatedAt,
		&w.UpdatedAt,
		&w.UserId,
	)
}

func modelToDomain(walletModel WalletModel) core_domain.Wallet {
	return core_domain.Wallet{
		Id:        walletModel.Id,
		Version:   walletModel.Version,
		Name:      &walletModel.Name,
		Balance:   walletModel.Balance,
		Currency:  &walletModel.Currency,
		Status:    walletModel.Status,
		CreatedAt: walletModel.CreatedAt,
		UpdatedAt: walletModel.UpdatedAt,
		UserId:    walletModel.UserId,
	}
}

func modelsToDomains(walletModels []WalletModel) []core_domain.Wallet {
	var walletDomains []core_domain.Wallet
	for _, m := range walletModels {
		walletDomain := modelToDomain(m)
		walletDomains = append(walletDomains, walletDomain)
	}

	return walletDomains
}
