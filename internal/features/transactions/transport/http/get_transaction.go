package transactions_tranport_http

import (
	"net/http"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
)

type GetTransactionResponse DTOTransactionResponse

func (h *TransactionsHTTPHandler) GetTransaction(
	rw http.ResponseWriter,
	r *http.Request,
) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	id, err := core_http_request.GetUUIDPathValue(r, "id")

	if err != nil {
		responseHandler.ErrorResponse(err, "get transfer by UUID")
		return
	}

	transactionDomain, err := h.transactionsService.GetTransactions(
		ctx,
		id,
	)

	if err != nil {
		responseHandler.ErrorResponse(err, "get transaction")
		return
	}

	response := GetTransactionResponse(NewDTOTransactionResponseFromDomain(transactionDomain))

	responseHandler.JSONResponse(response, http.StatusOK)
}
