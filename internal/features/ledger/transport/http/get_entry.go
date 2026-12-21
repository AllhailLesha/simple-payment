package ledger_transport_http

import (
	"net/http"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
)

type GetLedgerEntryResponse DTOLedgerEntryResponse

// GetLedgerEntry 		godoc
// @Summary 			Получение записи реестра
// @Description 		Получение детальной информации о конкретной записи реестра по её идентификатору
// @Tags 		    	ledger
// @Accept 		  		json
// @Produce 	      	json
// @Param 		    	id path uuid.UUID								true	"ID записи реестра"
// @Success 	      	200 {object} GetLedgerEntryResponse						"Детальная информация о записи"
// @Failure 	      	400 {object} core_http_response.ErrorResponse			"Bad Request"
// @Failure 	      	500 {object} core_http_response.ErrorResponse			"Internal server error"
// @Router 		    	/ledger/{id} [get]
func (h *LedgerHTTPHandler) GetLedgerEntry(
	rw http.ResponseWriter,
	r *http.Request,
) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	id, err := core_http_request.GetUUIDPathValue(r, "id")

	if err != nil {
		responseHandler.ErrorResponse(err, "get uuid from path")
		return
	}

	ledgerEntryDomain, err := h.ledgerService.GetLedgerEntry(ctx, id)

	if err != nil {
		responseHandler.ErrorResponse(err, "get ledger entry")
		return
	}

	response := GetLedgerEntryResponse(NewDTOLedgerEntyResponseFromDomain(ledgerEntryDomain))

	responseHandler.JSONResponse(response, http.StatusOK)
}
