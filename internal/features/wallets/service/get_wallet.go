package wallets_service

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	"uuid"
)

func (s *WalletService) GetWallet(
	ctx context.Context,
	id uuid.UUID,
) (core_domain.Wallet, error) {
	walletDomain, err := s.walletRepository.GetWallet(ctx, id)

	if err != nil {
		return core_domain.Wallet{}, fmt.Errorf(
			"get wallet from repository: %w",
			err,
		)
	}

	return walletDomain, nil
}
