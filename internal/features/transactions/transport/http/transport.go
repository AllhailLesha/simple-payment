package transactions_tranport_http

import (
	"context"
	"net/http"
	core_domain "simple-payment/internal/core/domain"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"
	core_http_middleware "simple-payment/internal/core/transport/http/middleware"
	core_http_transaction_middleware "simple-payment/internal/core/transport/http/middleware/transactions"
	core_http_server "simple-payment/internal/core/transport/http/server"
	core_http_types "simple-payment/internal/core/transport/http/types"
	"uuid"
)

type TransactionsHTTPHandler struct {
	transactionsService TransactionsService
}

func NewTransactionHTTPHandler(
	service TransactionsService,
) *TransactionsHTTPHandler {
	return &TransactionsHTTPHandler{
		transactionsService: service,
	}
}

type TransactionsService interface {
	CreateTransaction(
		ctx context.Context,
		title *string,
		idempotencyKey uuid.UUID,
		entries []core_http_types.LedgerEntry,
	) (core_domain.Transaction, error)

	GetPostgresPool() core_postgres_pool.Pool

	GetTransaction(
		ctx context.Context,
		id uuid.UUID,
	) (core_domain.Transaction, error)

	GetTransactions(
		ctx context.Context,
		limit *int,
		offset *int,
	) ([]core_domain.Transaction, error)
}

func (h *TransactionsHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/transactions",
			Handler: h.CreateTransaction,
			Middleware: []core_http_middleware.Middleware{
				core_http_transaction_middleware.TransactionIdemponcy(
					h.transactionsService.GetPostgresPool(),
				),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/transactions/{id}",
			Handler: h.GetTransaction,
		},
		{
			Method:  http.MethodGet,
			Path:    "/transactions",
			Handler: h.GetTransactions,
		},
	}
}
