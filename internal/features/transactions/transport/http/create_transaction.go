package transactions_tranport_http

import (
	"fmt"
	"net/http"
	core_errors "simple-payment/internal/core/errros"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
	core_http_types "simple-payment/internal/core/transport/http/types"
)

var idempotencyHeaderKey string = "Idempotency-Key"

type CreateTransactionRequest struct {
	Title   *string                       `json:"title" validate:"omitempty,min=1,max=255" example:"Превод по ипотеке"`
	Entries []core_http_types.LedgerEntry `json:"entries" validate:"required,len=2,dive" example:"[{\"wallet_id\":\"9c7a2c4b-54c4-437e-ba79-a11e0cb164c0\",\"amount\":500},{\"wallet_id\":\"1b2c3d4e-5f6a-7b8c-9d0e-1f2a3b4c5d6e\",\"amount\":-500}]"`
}

type CreateTransactionResponse DTOTransactionResponse

// CreateTransaction 	godoc
// @Summary 			Создание транзакции
// @Description 		Создание новой транзакции в системе с обязательным Idempotency-Key
// @Tags 		    	transactions
// @Accept 		  		json
// @Produce 	      	json
// @Param 		    	Idempotency-Key header uuid.UUID				true	"Idempotency-Key"
// @Param 		    	request body CreateTransactionRequest           true	"Тело запроса"
// @Success 	      	201 {object} CreateTransactionResponse					"Успешно созданная транзакция"
// @Failure 	      	400 {object} core_http_response.ErrorResponse			"Bad Request"
// @Failure 	      	500 {object} core_http_response.ErrorResponse           "Internal server error"
// @Router 		    	/transactions [post]
func (h *TransactionsHTTPHandler) CreateTransaction(
	rw http.ResponseWriter,
	r *http.Request,
) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	idempotencyKey, err := core_http_request.GetUUIDHeaderValue(r, idempotencyHeaderKey)

	if err != nil {
		responseHandler.ErrorResponse(
			core_errors.ErrInvalidArgument,
			fmt.Sprintf("To execute transaction need Header: %s", idempotencyKey),
		)
		return
	}

	var createTransactionRequest CreateTransactionRequest

	if err := core_http_request.DecodeAndValidateRequest(r, &createTransactionRequest); err != nil {
		responseHandler.ErrorResponse(
			err,
			"decode and validate create transaction",
		)
		return
	}

	transactionDomain, err := h.transactionsService.CreateTransaction(
		ctx,
		createTransactionRequest.Title,
		idempotencyKey,
		createTransactionRequest.Entries,
	)

	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"Create transaction",
		)
		return
	}

	response := CreateTransactionResponse(NewDTOTransactionResponseFromDomain(transactionDomain))

	responseHandler.JSONResponse(response, http.StatusCreated)
}
