package users_transport_http

import (
	"net/http"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
)

// DeleteUser 		godoc
// @Summary 		Удалиние пользователя
// @Description 	Удаление пользователя из платежной системы
// @Tags 			users
// @Param 			id path uuid.UUID								true	"ID удаляемого пользователя (формат -- UUID)"
// @Success 		204	"Успешное удаление пользователя"
// @Failure 		400 {object} core_http_response.ErrorResponse			"Bad request"
// @Failure 		404 {object} core_http_response.ErrorResponse 			"Not found"
// @Failure 		500 {object} core_http_response.ErrorResponse			"Internal server error"
// @Router			/users [delete]
func (h *UsersHTTPHandler) DeleteUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	id, err := core_http_request.GetUUIDPathValue(r, "id")

	if err != nil {
		responseHandler.ErrorResponse(err, "failed get user uuid")
		return
	}

	if err := h.usersService.DeleteUser(ctx, id); err != nil {
		responseHandler.ErrorResponse(err, "failed delete user")
		return
	}

	responseHandler.NoContentResponse()
}
