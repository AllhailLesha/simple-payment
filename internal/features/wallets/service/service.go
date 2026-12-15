package wallets_service

import (
	"context"
	core_domain "simple-payment/internal/core/domain"
	"uuid"
)

type WalletService struct {
	walletRepository WalletRepository
}

func NewWalletService(wr WalletRepository) *WalletService {
	return &WalletService{
		walletRepository: wr,
	}
}

type WalletRepository interface {
	CreateWallet(
		ctx context.Context,
		wallet core_domain.Wallet,
	) (core_domain.Wallet, error)

	GetWallets(
		ctx context.Context,
		userId *uuid.UUID,
		pagination core_domain.Pagination,
	) ([]core_domain.Wallet, error)

	GetWallet(
		ctx context.Context,
		id uuid.UUID,
	) (core_domain.Wallet, error)

	DeleteWallet(
		ctx context.Context,
		id uuid.UUID,
	) error

	PatchWallet(
		ctx context.Context,
		walletPatch core_domain.Wallet,
	) (core_domain.Wallet, error)
}
