package transactions_tranport_http

import (
	"net/http"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
)

type GetTransactionsResponse []DTOTransactionResponse

// GetTransactions 		godoc
// @Summary 			Получение списка транзакций
// @Description 		Получение списка транзакций с пагинацией
// @Tags 		    	transactions
// @Accept 		  		json
// @Produce 	    	json
// @Param 		    	limit 	query int                              	false	"Лимит записей"
// @Param 		    	offset 	query int                             	false	"Смещение записей"
// @Success 	    	200 {object} GetTransactionsResponse					"Список транзакций"
// @Failure 	    	400 {object} core_http_response.ErrorResponse			"Bad Request"
// @Failure 	    	500 {object} core_http_response.ErrorResponse			"Internal server error"
// @Router 		    	/transactions [get]
func (h *TransactionsHTTPHandler) GetTransactions(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	limit, err := core_http_request.GetIntQueryParam(r, "limit")

	if err != nil {
		responseHandler.ErrorResponse(err, "failed get `limit` from query param")
		return
	}

	offset, err := core_http_request.GetIntQueryParam(r, "offset")

	if err != nil {
		responseHandler.ErrorResponse(err, "failed get `offset` from query param")
		return
	}

	transactionDomains, err := h.transactionsService.GetTransactions(ctx, limit, offset)

	if err != nil {
		responseHandler.ErrorResponse(err, "get transactions")
		return
	}

	response := GetTransactionsResponse(NewDTOTransactionsResponseFromDomains(transactionDomains))

	responseHandler.JSONResponse(response, http.StatusOK)
}
