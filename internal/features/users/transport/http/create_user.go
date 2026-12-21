package users_transport_http

import (
	"net/http"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
)

type CreateUserRequest struct {
	Name string `json:"name" validate:"required" example:"Bob"`
}

type CreateUserResponse UserDTOResponse

// CreateUser 		godoc
// @Summary 		Создание пользователя
// @Description 	Создание нового пользователя в платежной системе
// @Tags 			users
// @Accept 			json
// @Produce 		json
// @Param 			request body CreateUserRequest					true	"CreateUser Тело запроса"
// @Success 		201 {object} CreateUserResponse							"Успешно созданный пользователь"
// @Failure 		400 {object} core_http_response.ErrorResponse			"Bad Request"
// @Failure 		500 {object} core_http_response.ErrorResponse			"Internal server error"
// @Router			/users [post]
func (h *UsersHTTPHandler) CreateUser(rw http.ResponseWriter, r *http.Request) {
	// Получаем логгер из контекста запроса. Который ранее был выставлен в Middleware Logger
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	// получаем и валидируем параметры, из тела запроса
	var createUserRequest CreateUserRequest

	if err := core_http_request.DecodeAndValidateRequest(r, &createUserRequest); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate request body")
		return
	}

	// Запускаем уровень сервиса
	userDomain, err := h.usersService.CreateUser(ctx, createUserRequest.Name)

	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create user")
		return
	}

	response := CreateUserResponse(UserDTOResponseFromDomain(userDomain))

	responseHandler.JSONResponse(response, http.StatusCreated)
}
