package wallets_transport_http

import (
	"net/http"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
)

type GetWalletResponse WalletDTOResponse

// GetWallet 		  godoc
// @Summary           Получить кошелек
// @Description       Получает детальную информацию о кошельке по его уникальному идентификатору (UUID)
// @Tags              wallets
// @Accept            json
// @Produce           json
// @Param             id path uuid.UUID                            true		"ID кошелька"
// @Success           200 {object} GetWalletResponse                   		"Детальная информация о кошельке"
// @Failure           400 {object} core_http_response.ErrorResponse    		"Ошибка валидации запроса"
// @Failure           404 {object} core_http_response.ErrorResponse    		"Ресурс не найден"
// @Failure           500 {object} core_http_response.ErrorResponse    		"Внутренняя ошибка сервера"
// @Router            /wallets/{id} [get]
func (h *WalletsHTTPHandler) GetWallet(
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

	walletDomain, err := h.walletsService.GetWallet(ctx, id)

	if err != nil {
		responseHandler.ErrorResponse(err, "get wallet")
		return
	}

	response := GetWalletResponse(NewWalletDTOResponse(walletDomain))

	responseHandler.JSONResponse(response, http.StatusOK)
}
