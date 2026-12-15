package wallets_service

import (
	"context"
	"fmt"
	core_domain "simple-payment/internal/core/domain"
	"uuid"
)

func (s *WalletService) GetWallets(
	ctx context.Context,
	userId *uuid.UUID,
	limit *int,
	offset *int,
) ([]core_domain.Wallet, error) {
	pagination := core_domain.NewPagination(limit, offset)

	if err := pagination.Validate(); err != nil {
		return nil, fmt.Errorf(
			"validate pagination param: %w",
			err,
		)
	}

	walletDomains, err := s.walletRepository.GetWallets(ctx, userId, pagination)

	if err != nil {
		return nil, fmt.Errorf(
			"get wallets from repository: %w",
			err,
		)
	}

	return walletDomains, nil
}
