package wallets_transport_http

import (
	"net/http"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
)

func (h *WalletsHTTPHandler) DeleteWallet(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	id, err := core_http_request.GetUUIDPathValue(r, "id")

	if err != nil {
		responseHandler.ErrorResponse(err, "failed get wallet id from path")
		return
	}

	if err := h.walletsService.DeleteWallet(ctx, id); err != nil {
		responseHandler.ErrorResponse(err, "delete wallet by id")
		return
	}

	responseHandler.NoContentResponse()
}
