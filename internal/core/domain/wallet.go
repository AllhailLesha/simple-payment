package core_domain

import (
	"fmt"
	core_errors "simple-payment/internal/core/errros"
	"slices"
	"time"
	"uuid"
)

type WalletStatus string

var (
	WalletActive WalletStatus = "active"
	WalletFrozen WalletStatus = "frozen"
	WalletClosed WalletStatus = "closed"
)

var ValidWalletStatus = []WalletStatus{
	WalletActive, WalletClosed, WalletFrozen,
}

type Wallet struct {
	Id        uuid.UUID
	Version   int64
	Name      *string
	Balance   int64
	Currency  *string
	Status    WalletStatus
	CreatedAt time.Time
	UpdatedAt *time.Time
	UserId    uuid.UUID
}

func NewWallet(
	id uuid.UUID,
	version int64,
	name *string,
	currency *string,
	balance int64,
	userId uuid.UUID,
) Wallet {
	return Wallet{
		Id:        id,
		Version:   1,
		Name:      name,
		Balance:   balance,
		Currency:  currency,
		Status:    WalletActive,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: nil,
		UserId:    userId,
	}
}

func CreateWallet(
	name *string,
	currency *string,
	userId uuid.UUID,
) Wallet {
	var (
		id              uuid.UUID = uuid.New()
		version         int64     = 1
		currencyDefault string    = "RUB"
		balance         int64     = 1000
	)

	if currency == nil {
		currency = &currencyDefault
	}

	if name == nil {
		s := fmt.Sprintf("%s_%s", *currency, id)
		name = &s
	}

	return NewWallet(
		id,
		version,
		name,
		currency,
		balance,
		userId,
	)
}

func (w *Wallet) Validate() error {
	nameLen := len([]rune(*w.Name))

	if nameLen < 1 || nameLen > 100 {
		return fmt.Errorf(
			"Wallet `name` len must be between 1 and 100 symbols",
			core_errors.ErrInvalidArgument,
		)
	}

	currencyLen := len([]rune(*w.Currency))

	if currencyLen != 3 {
		return fmt.Errorf(
			"Wallet `currency` len must be 3 symbols. Example: 'RUB'",
			core_errors.ErrInvalidArgument,
		)
	}

	return nil
}

func (w *Wallet) ApplyPatch(p WalletPatch) error {
	if err := p.Validate(); err != nil {
		return fmt.Errorf("failed validate patch wallet: %w", err)
	}

	tmp := *w

	if p.Name.Set {
		*tmp.Name = *p.Name.Value
	}

	if p.Balance.Set {
		tmp.Balance = *p.Balance.Value
	}

	if p.Currency.Set {
		*tmp.Currency = *p.Currency.Value
	}

	if p.Status.Set {
		tmp.Status = *p.Status.Value
	}

	*w = tmp

	return nil
}

type WalletPatch struct {
	Name     Nullable[string]
	Balance  Nullable[int64]
	Currency Nullable[string]
	Status   Nullable[WalletStatus]
}

func NewWalletPatch(
	name Nullable[string],
	balance Nullable[int64],
	currency Nullable[string],
	status Nullable[WalletStatus],
) WalletPatch {
	return WalletPatch{
		Name:     name,
		Balance:  balance,
		Currency: currency,
		Status:   status,
	}
}

func (p *WalletPatch) Validate() error {
	if p.Name.Set && p.Name.Value == nil {
		return fmt.Errorf(
			"filed `name` can't be null: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if p.Balance.Set {
		if p.Balance.Value == nil {
			return fmt.Errorf(
				"filed `balance` can't be null: %w",
				core_errors.ErrInvalidArgument,
			)
		} else if *p.Balance.Value < 0 {
			return fmt.Errorf(
				"`balance` can't be negative: %w",
				core_errors.ErrInvalidArgument,
			)
		}
	}

	if p.Currency.Set {
		currencyLen := len([]rune(*p.Currency.Value))
		if p.Currency.Value == nil {
			return fmt.Errorf(
				"filed `currency` can't be null: %w",
				core_errors.ErrInvalidArgument,
			)
		} else if currencyLen != 3 {
			return fmt.Errorf(
				"filed `currency` len must be 3 sybmols",
				core_errors.ErrInvalidArgument,
			)
		}
	}

	if p.Status.Set {
		if p.Status.Value == nil {
			return fmt.Errorf(
				"filed `name` can't be null: %w",
				core_errors.ErrInvalidArgument,
			)
		} else if !slices.Contains(ValidWalletStatus, *p.Status.Value) {
			return fmt.Errorf(
				"filed `status` must have one of the values: %v : %w",
				ValidWalletStatus,
				core_errors.ErrInvalidArgument,
			)
		}
	}

	return nil
}

type WalletForTransaction struct {
	Version int64
	Balance int64
}
