package ledger_transport_http

import (
	"net/http"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
)

type GetLedgerEntriesResponse []DTOLedgerEntryResponse

// GetLedgerEntries 	godoc
// @Summary 			Получение записей реестра
// @Description 		Получение списка записей реестра с фильтрацией по ID кошелька или ID транзакции, а также с пагинацией
// @Tags 		    	ledger
// @Accept 		  		json
// @Produce 	      	json
// @Param 		    	wallet_id 		query uuid.UUID						false	"ID кошелька"
// @Param 		    	transaction_id 	query uuid.UUID						false	"ID транзакции"
// @Param 		    	limit 			query int							false	"Лимит записей"
// @Param 		    	offset 			query int							false	"Смещение записей"
// @Success 	      	200 {object} DTOLedgerEntryResponse							"Список записей реестра"
// @Failure 	      	400 {object} core_http_response.ErrorResponse				"Bad Request"
// @Failure 	      	500 {object} core_http_response.ErrorResponse				"Internal server error"
// @Router		    	/ledger [get]
func (h *LedgerHTTPHandler) GetLedgerEntries(
	rw http.ResponseWriter,
	r *http.Request,
) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	walletId, err := core_http_request.GetUUIDQueryParam(r, "wallet_id")

	if err != nil {
		responseHandler.ErrorResponse(err, "failed get wallet id from query param")
		return
	}

	transactionsId, err := core_http_request.GetUUIDQueryParam(r, "transaction_id")

	if err != nil {
		responseHandler.ErrorResponse(err, "failed get transaction_id from query param")
		return
	}

	limit, err := core_http_request.GetIntQueryParam(r, "limit")

	if err != nil {
		responseHandler.ErrorResponse(err, "failed get limit from query param")
		return
	}

	offset, err := core_http_request.GetIntQueryParam(r, "offset")

	if err != nil {
		responseHandler.ErrorResponse(err, "failed get offset from query param")
		return
	}

	ledgerDomains, err := h.ledgerService.GetLedgerEntries(ctx, walletId, transactionsId, limit, offset)

	if err != nil {
		responseHandler.ErrorResponse(err, "get ledger entries")
		return
	}

	response := GetLedgerEntriesResponse(NewDTOLedgerEntriesResonseFromDomains(ledgerDomains))

	responseHandler.JSONResponse(response, http.StatusOK)
}
