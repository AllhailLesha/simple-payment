package wallets_transport_http

import (
	"net/http"
	core_errors "simple-payment/internal/core/errros"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
)

type GetWalletsResponse []WalletDTOResponse

// GetWallets 		  godoc
// @Summary           Получить список кошельков
// @Description       Получает список кошельков пользователя с поддержкой пагинации (limit, offset). Параметр user_id обязателен
// @Tags              wallets
// @Accept            json
// @Produce           json
// @Param             user_id 	query uuid.UUID                    true		"ID пользователя"
// @Param             limit 	query int                          false	"Лимит записей"
// @Param             offset 	query int                          false	"Смещение записей"
// @Success           200 {array} WalletDTOResponse                     	"Список кошельков"
// @Failure           400 {object} core_http_response.ErrorResponse     	"Ошибка валидации запроса"
// @Failure           500 {object} core_http_response.ErrorResponse     	"Внутренняя ошибка сервера"
// @Router            /wallets [get]
func (h *WalletsHTTPHandler) GetWallets(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	userId, err := core_http_request.GetUUIDQueryParam(r, "user_id")

	if err != nil {
		responseHandler.ErrorResponse(err, "failed get `user_id` from path")
		return
	}

	if userId == nil {
		responseHandler.ErrorResponse(core_errors.ErrInvalidArgument, "`user_id` query param cann't be NULL")
		return
	}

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

	walletDomains, err := h.walletsService.GetWallets(ctx, userId, limit, offset)

	if err != nil {
		responseHandler.ErrorResponse(err, "get wallets by user_id")
		return
	}

	response := GetWalletsResponse(NewWalletsDTOResponse(walletDomains))

	responseHandler.JSONResponse(response, http.StatusOK)
}
