package wallets_service

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	"uuid"
)

func (s *WalletService) PatchWallet(
	ctx context.Context,
	walletPatch core_domain.WalletPatch,
	id uuid.UUID,
) (core_domain.Wallet, error) {
	wallet, err := s.walletRepository.GetWallet(ctx, id)

	if err != nil {
		return core_domain.Wallet{}, fmt.Errorf(
			"failed get patched wallet from repository: %w",
			err,
		)
	}

	if err := wallet.ApplyPatch(walletPatch); err != nil {
		return core_domain.Wallet{}, fmt.Errorf(
			"failed apply patch to patched wallet: %w",
			err,
		)
	}

	walletDomain, err := s.walletRepository.PatchWallet(ctx, wallet)

	if err != nil {
		return core_domain.Wallet{}, fmt.Errorf(
			"update wallet: %w",
			err,
		)
	}

	return walletDomain, nil
}
