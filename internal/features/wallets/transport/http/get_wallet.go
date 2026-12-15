package wallets_transport_http

import (
	"net/http"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
)

type GetWalletResponse WalletDTOResponse

func (h *WalletsHTTPHandler) GetWallet(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	id, err := core_http_request.GetUUIDPathValue(r, "id")

	if err != nil {
		responseHandler.ErrorResponse(err, "get uuid from path")
		return
	}

	walletDomain, err := h.walletsService.GetWallet(ctx, id)

	if err != nil {
		responseHandler.ErrorResponse(err, "get wallet")
		return
	}

	response := GetWalletResponse(NewWalletDTOResponse(walletDomain))

	responseHandler.JSONResponse(response, http.StatusOK)
}
