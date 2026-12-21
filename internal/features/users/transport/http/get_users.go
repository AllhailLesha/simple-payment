package users_transport_http

import (
	"net/http"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
)

type GetUsersResponse []UserDTOResponse

// GetUsers 		godoc
// @Summary 		Получение списка пользователей
// @Desctiption 	Просмотр списка пользователей с опциональной пагинацией
// @Tags 			users
// @Produce 		json
// @Param 			limit 	query int false							"Количество получаемых пользователей"
// @Param 			offset 	query int false 						"Смещение списка пользователей"
// @Success 		200 {object} GetUsersResponse					"Список пользователей"
// @Failure 		400 {object} core_http_response.ErrorResponse 	"Bad request"
// @Failure 		500 {object} core_http_response.ErrorResponse 	"Internal server error"
// @Router 			/users [get]
func (h *UsersHTTPHandler) GetUsers(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	limit, err := core_http_request.GetIntQueryParam(r, "limit")

	if err != nil {
		responseHandler.ErrorResponse(err, "get `limit` from query param")
		return
	}

	offset, err := core_http_request.GetIntQueryParam(r, "offset")

	if err != nil {
		responseHandler.ErrorResponse(err, "get `offset` from query param")
		return
	}

	userDomains, err := h.usersService.GetUsers(ctx, limit, offset)

	response := GetUsersResponse(UserDTOResponseFromDomains(userDomains))

	responseHandler.JSONResponse(response, http.StatusOK)
}
