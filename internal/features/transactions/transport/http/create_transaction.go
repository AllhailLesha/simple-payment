package transactions_tranport_http

import (
	"fmt"
	"net/http"
	core_errors "simple-payment/internal/core/errros"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
	core_http_types "simple-payment/internal/core/transport/http/types"
)

var idempotencyHeaderKey string = "Idempotency-Key"

type CreateTransactionRequest struct {
	Title   *string                         `json:"title" validate:"omitempty,min=1,max=255"`
	Entries []core_http_types.LedgerEntries `json:"entries" validate:"required,len=2,dive"`
}

type CreateTransactionResponse DTOTransactionResponse

func (h *TransactionsHTTPHandler) CreateTransaction(
	rw http.ResponseWriter,
	r *http.Request,
) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	idempotencyKey, err := core_http_request.GetUUIDHeaderValue(r, idempotencyHeaderKey)

	if err != nil {
		responseHandler.ErrorResponse(
			core_errors.ErrInvalidArgument,
			fmt.Sprintf("To execute transaction need Header: %s", idempotencyKey),
		)
		return
	}

	var createTransactionRequest CreateTransactionRequest

	if err := core_http_request.DecodeAndValidateRequest(r, &createTransactionRequest); err != nil {
		responseHandler.ErrorResponse(
			err,
			"decode and validate create transaction",
		)
		return
	}

	transactionDomain, err := h.transactionsService.CreateTransaction(
		ctx,
		createTransactionRequest.Title,
		idempotencyKey,
		createTransactionRequest.Entries,
	)

	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"Create transaction",
		)
		return
	}

	response := CreateTransactionResponse(NewDTOTransactionResponseFromDomain(transactionDomain))

	responseHandler.JSONResponse(response, http.StatusCreated)
}
