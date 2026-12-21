package users_transport_http

import (
	"net/http"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
)

type GetUserResponse UserDTOResponse

// GetUser			godoc
// @Summary			Получение пользователя
// @Description 	Получение пользователя платежной системы по UUID
// @Tags			users
// @Produce			json
// @Param			id path uuid.UUID								true	"ID получаемого пользователя ( формат -- UUID )"
// @Success 		200 {object} GetUserResponse							"Пользователь успешно найден"
// @Failure 		400 {object} core_http_response.ErrorResponse			"Bad request"
// @Failure 		404 {object} core_http_response.ErrorResponse			"Not found"
// @Failure 		500 {object} core_http_response.ErrorResponse			"Internal server error"
// @Router			/users/{id} [get]
func (h *UsersHTTPHandler) GetUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	id, err := core_http_request.GetUUIDPathValue(r, "id")

	if err != nil {
		responseHandler.ErrorResponse(err, "failed get user uuid")
		return
	}

	userDomain, err := h.usersService.GetUser(ctx, id)

	if err != nil {
		responseHandler.ErrorResponse(err, "failed get user")
		return
	}

	response := GetUserResponse(UserDTOResponseFromDomain(userDomain))

	responseHandler.JSONResponse(response, http.StatusOK)
}
