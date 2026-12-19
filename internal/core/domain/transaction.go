package core_domain

import (
	"fmt"
	core_errors "simple-payment/internal/core/errros"
	"time"
	"uuid"
)

type Transaction struct {
	Id             uuid.UUID
	Title          string
	IdempotencyKey uuid.UUID
	CreatedAt      time.Time
}

func NewTransaction(
	title *string,
	idempotencyKey uuid.UUID,
) Transaction {
	id := uuid.New()
	createdAt := time.Now().UTC()

	if title == nil {
		str := fmt.Sprintf("%s_%v", id, createdAt)
		title = &str
	}

	return Transaction{
		Id:             id,
		Title:          *title,
		IdempotencyKey: idempotencyKey,
		CreatedAt:      createdAt,
	}
}

func (t *Transaction) Validate() error {
	titleLen := len([]rune(t.Title))

	if titleLen < 1 || titleLen > 255 {
		return fmt.Errorf(
			"Transaction `title` length must be between 1 and 255 symbols: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if l, wl := len(t.IdempotencyKey.String()), 36; l != wl {
		return fmt.Errorf(
			"Invalid transaction `Idempotency-Key`: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	return nil
}
