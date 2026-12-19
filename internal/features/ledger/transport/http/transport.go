package ledger_transport_http

import (
	"context"
	"net/http"
	core_domain "simple-payment/internal/core/domain"
	core_http_server "simple-payment/internal/core/transport/http/server"
	"uuid"
)

type LedgerHTTPHandler struct {
	ledgerService LedgerService
}

func NewLedgerHTTPHandler(s LedgerService) *LedgerHTTPHandler {
	return &LedgerHTTPHandler{
		ledgerService: s,
	}
}

type LedgerService interface {
	GetLedgerEntries(
		ctx context.Context,
		walletId *uuid.UUID,
		transactionId *uuid.UUID,
		limit *int,
		offset *int,
	) ([]core_domain.LedgerEntry, error)

	GetLedgerEntry(
		ctx context.Context,
		id uuid.UUID,
	) (core_domain.LedgerEntry, error)
}

func (h *LedgerHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodGet,
			Path:    "/ledger",
			Handler: h.GetLedgerEntries,
		},
		{
			Method:  http.MethodGet,
			Path:    "/ledger/{id}",
			Handler: h.GetLedgerEntry,
		},
	}
}
