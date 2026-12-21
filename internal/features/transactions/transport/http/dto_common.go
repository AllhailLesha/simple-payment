package transactions_tranport_http

import (
	core_domain "simple-payment/internal/core/domain"
	"time"
	"uuid"
)

type DTOTransactionResponse struct {
	Id             uuid.UUID `json:"id" example:"f47ac10b-58cc-4372-a567-0e02b2c3d479"`
	Title          string    `json:"title" example:"Payment for services"`
	IdempotencyKey uuid.UUID `json:"idempotency_key" example:"a1b2c3d4-e5f6-4a5b-8c9d-0e1f2a3b4c5d"`
	CreatedAt      time.Time `json:"created_at" example:"2026-12-21T20:00:00Z"`
}

func NewDTOTransactionResponseFromDomain(
	transactionDomain core_domain.Transaction,
) DTOTransactionResponse {
	return DTOTransactionResponse{
		Id:             transactionDomain.Id,
		Title:          transactionDomain.Title,
		IdempotencyKey: transactionDomain.IdempotencyKey,
		CreatedAt:      transactionDomain.CreatedAt,
	}
}

func NewDTOTransactionsResponseFromDomains(
	transactionDomains []core_domain.Transaction,
) []DTOTransactionResponse {
	var DTOTransactionsResponse []DTOTransactionResponse

	for _, d := range transactionDomains {
		dto := NewDTOTransactionResponseFromDomain(d)

		DTOTransactionsResponse = append(DTOTransactionsResponse, dto)
	}

	return DTOTransactionsResponse
}
