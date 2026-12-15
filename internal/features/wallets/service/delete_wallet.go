package wallets_service

import (
	"context"
	"fmt"
	"uuid"
)

func (s *WalletService) DeleteWallet(
	ctx context.Context,
	id uuid.UUID,
) error {
	if err := s.walletRepository.DeleteWallet(ctx, id); err != nil {
		return fmt.Errorf("delete wallet by id from repository: %w", err)
	}

	return nil
}
