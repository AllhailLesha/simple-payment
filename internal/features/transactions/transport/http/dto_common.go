package transactions_tranport_http

import (
	core_domain "simple-payment/internal/core/domain"
	"time"
	"uuid"
)

type DTOTransactionResponse struct {
	Id             uuid.UUID `json:"id"`
	Title          string    `json:"title"`
	IdempotencyKey uuid.UUID `json:"idempotency_key"`
	CreatedAt      time.Time `json:"created_at"`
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
