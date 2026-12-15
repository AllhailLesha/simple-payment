package wallets_service

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	"uuid"
)

func (s *WalletService) CreateWallet(
	ctx context.Context,
	name *string,
	currency *string,
	userId uuid.UUID,
) (core_domain.Wallet, error) {
	walletDomain := core_domain.CreateWallet(
		name,
		currency,
		userId,
	)

	if err := walletDomain.Validate(); err != nil {
		return core_domain.Wallet{}, fmt.Errorf(
			"Validate wallet: %w",
			err,
		)
	}

	walletDomain, err := s.walletRepository.CreateWallet(ctx, walletDomain)

	if err != nil {
		return core_domain.Wallet{}, fmt.Errorf(
			"create wallet in repository: %w",
			err,
		)
	}

	return walletDomain, nil
}
