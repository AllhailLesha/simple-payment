package transactions_tranport_http

import (
	"net/http"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
)

type GetTransactionResponse DTOTransactionResponse

// GetTransaction 		godoc
// @Summary 			Получение транзакции
// @Description 		Получение детальной информации о конкретной транзакции по её идентификатору
// @Tags 		    	transactions
// @Accept 		  		json
// @Produce 	    	json
// @Param 		    	id path uuid.UUID                            	true	"ID транзакции"
// @Success 	    	200 {object} GetTransactionResponse						"Детальная информация о транзакции"
// @Failure 	    	400 {object} core_http_response.ErrorResponse			"Bad Request"
// @Failure 	    	500 {object} core_http_response.ErrorResponse			"Internal server error"
// @Router 		    	/transactions/{id} [get]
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

	transactionDomain, err := h.transactionsService.GetTransaction(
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
