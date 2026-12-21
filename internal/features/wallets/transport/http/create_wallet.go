package wallets_transport_http

import (
	"net/http"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
	"uuid"
)

type CreateWalletRequest struct {
	Name     *string   `json:"name" validate:"omitempty,min=1,max=100"`
	Currency *string   `json:"currency" validate:"omitempty,min=3,max=3"`
	UserId   uuid.UUID `json:"user_id" validate:"required"`
}

type CreateWalletResponse WalletDTOResponse

// CreateWallets 		godoc
// @Summary           	Создать кошелек
// @Description       	Создает новый кошелек для пользователя. Поля name (1-100 символов) и currency (3 символа, например "RUB") являются необязательными. UserId обязателен
// @Tags              	wallets
// @Accept            	json
// @Produce           	json
// @Param             	request body CreateWalletRequest              true		"Тело запроса"
// @Success           	201 {object} CreateWalletResponse                 		"Успешно создан кошелек"
// @Failure           	400 {object} core_http_response.ErrorResponse     		"Ошибка валидации запроса"
// @Failure           	500 {object} core_http_response.ErrorResponse     		"Внутренняя ошибка сервера"
// @Router             	/wallets [post]
func (h *WalletsHTTPHandler) CreateWallets(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	var createWalletRequest CreateWalletRequest

	if err := core_http_request.DecodeAndValidateRequest(r, &createWalletRequest); err != nil {
		responseHandler.ErrorResponse(err, "Decode and validate create wallet")
		return
	}

	walletDomain, err := h.walletsService.CreateWallet(
		ctx,
		createWalletRequest.Name,
		createWalletRequest.Currency,
		createWalletRequest.UserId,
	)

	if err != nil {
		responseHandler.ErrorResponse(err, "failed create wallet")
		return
	}

	response := CreateWalletResponse(NewWalletDTOResponse(walletDomain))

	responseHandler.JSONResponse(response, http.StatusCreated)
}
