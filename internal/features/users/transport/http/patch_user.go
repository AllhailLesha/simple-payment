package users_transport_http

import (
	"fmt"
	"net/http"
	core_domain "simple-payment/internal/core/domain"
	core_errors "simple-payment/internal/core/errros"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
	core_http_types "simple-payment/internal/core/transport/http/types"
)

type PatchUserRequest struct {
	Name core_http_types.Nullable[string] `json:"name" swaggertype:"string" example:"Alice"`
}

func (p *PatchUserRequest) Validate() error {
	if p.Name.Set {
		if p.Name.Value == nil {
			return fmt.Errorf(
				"Field `name` can't be nil %w",
				core_errors.ErrInvalidArgument,
			)
		}

		nameLen := len([]rune(*p.Name.Value))

		if nameLen < 1 || nameLen > 255 {
			return fmt.Errorf(
				"Filed `name` len must be between 1 and 255 symbols: %w",
				core_errors.ErrInvalidArgument,
			)
		}
	}

	return nil
}

type PatchUserResponse UserDTOResponse

// PatchUser 		godoc
// @Summary 		Изменение пользователя
// @Description 	Частичное изменение пользователя платежной системы по UUID
// @Tags 			users
// @Accept 			json
// @Produce 		json
// @Param 			request body PatchUserRequest					true	"PatchUser Тело запроса"
// @Param 			id path uuid.UUID								true	"ID изменяемого пользователя"
// @Success 		200 {object} PatchUserResponse							"Успешно измененный пользатель"
// @Failure			400 {object} core_http_response.ErrorResponse			"Bad request"
// @Failure 		404	{object} core_http_response.ErrorResponse			"Not Found"
// @Failure 		500 {object} core_http_response.ErrorResponse			"Internal server error"
// @Router			/users/{id} [patch]
func (h *UsersHTTPHandler) PatchUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	id, err := core_http_request.GetUUIDPathValue(r, "id")

	if err != nil {
		responseHandler.ErrorResponse(err, "failed get user id from path")
		return
	}

	var patchUserRequest PatchUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &patchUserRequest); err != nil {
		responseHandler.ErrorResponse(err, "decode and validate patch user param")
		return
	}

	userPatch := newUserPatchFromRequest(patchUserRequest)

	userDomain, err := h.usersService.PatchUser(ctx, id, userPatch)

	if err != nil {
		responseHandler.ErrorResponse(err, "failed patch user")
		return
	}

	response := PatchUserResponse(UserDTOResponseFromDomain(userDomain))

	responseHandler.JSONResponse(response, http.StatusOK)
}

func newUserPatchFromRequest(request PatchUserRequest) core_domain.UserPatch {
	return core_domain.NewUserPatch(request.Name.ToDomain())
}
