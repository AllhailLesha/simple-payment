package users_transport_http

import (
	"net/http"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
)

type GetUserResponse UserDTOResponse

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
