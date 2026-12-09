package users_transport_http

import (
	"net/http"
	core_http_request "simple-payment/internal/core/transport/http/request"
)

type CreateUserRequest struct {
	Name string `json:"name" validate:"required"`
}

type CreateUserResponse struct {
}

func (h *UsersHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	// Получаем логгер из контекста запроса. Который ранее был выставлен в Middleware Logger
	ctx := r.Context()
	// logger := core_logger.FromContext(ctx)
	// response
	// responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	// получаем и валидируем параметры, из тела запроса
	var createUserRequest CreateUserRequest

	core_http_request.DecodeAndValidateRequest(r, createUserRequest)

	// Запускаем уровень сервиса
	h.usersService.CreateUser(ctx, createUserRequest.Name)
}
