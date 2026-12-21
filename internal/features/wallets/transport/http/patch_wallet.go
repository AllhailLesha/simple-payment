package wallets_transport_http

import (
	"fmt"
	"net/http"
	core_domain "simple-payment/internal/core/domain"
	core_errors "simple-payment/internal/core/errros"
	core_logger "simple-payment/internal/core/logger"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
	core_http_types "simple-payment/internal/core/transport/http/types"
	"slices"
)

type PatchWalletRequest struct {
	Name     core_http_types.Nullable[string]                   `json:"name" swaggertype:"string" example:"Кошелек для Денег"`
	Balance  core_http_types.Nullable[int64]                    `json:"balance" swaggertype:"int" example:"100"`
	Currency core_http_types.Nullable[string]                   `json:"currency" swaggertype:"string" example:"USD"`
	Status   core_http_types.Nullable[core_domain.WalletStatus] `json:"status" swaggertype:"string" example:"active|closed|frozen"`
}

type PatchWalletResponse WalletDTOResponse

func (p *PatchWalletRequest) Validate() error {
	if p.Name.Set && p.Name.Value == nil {
		return fmt.Errorf(
			"filed `name` can't be null: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if p.Balance.Set {
		if p.Balance.Value == nil {
			return fmt.Errorf(
				"filed `balance` can't be null: %w",
				core_errors.ErrInvalidArgument,
			)
		} else if *p.Balance.Value < 0 {
			return fmt.Errorf(
				"`balance` can't be negative: %w",
				core_errors.ErrInvalidArgument,
			)
		}
	}

	if p.Currency.Set {
		currencyLen := len([]rune(*p.Currency.Value))
		if p.Currency.Value == nil {
			return fmt.Errorf(
				"filed `currency` can't be null: %w",
				core_errors.ErrInvalidArgument,
			)
		} else if currencyLen != 3 {
			return fmt.Errorf(
				"filed `currency` len must be 3 sybmols",
				core_errors.ErrInvalidArgument,
			)
		}
	}

	if p.Status.Set {
		if p.Status.Value == nil {
			return fmt.Errorf(
				"filed `name` can't be null: %w",
				core_errors.ErrInvalidArgument,
			)
		} else if !slices.Contains(core_domain.ValidWalletStatus, *p.Status.Value) {
			return fmt.Errorf(
				"filed `status` must have one of the values: %v : %w",
				core_domain.ValidWalletStatus,
				core_errors.ErrInvalidArgument,
			)
		}
	}

	return nil
}

// PatchWallet 		  godoc
// @Summary           Обновить кошелек
// @Description       Частичное обновление данных кошелька (имя, баланс, валюта, статус). Валидация данных выполняется на основе предоставленных полей
// @Tags              wallets
// @Accept            json
// @Produce           json
// @Param             request body PatchWalletRequest               true	"Тело запроса"
// @Success           200 {object} PatchWalletResponse                  	"Обновленный кошелек"
// @Failure           400 {object} core_http_response.ErrorResponse     	"Ошибка валидации запроса"
// @Failure           404 {object} core_http_response.ErrorResponse     	"Ресурс не найден"
// @Failure           409 {object} core_http_response.ErrorResponse     	"Конфликт данных"
// @Failure           500 {object} core_http_response.ErrorResponse     	"Внутренняя ошибка сервера"
// @Router            /wallets/{id} [patch]
func (h *WalletsHTTPHandler) PatchWallet(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

	id, err := core_http_request.GetUUIDPathValue(r, "id")

	if err != nil {
		responseHandler.ErrorResponse(err, "failed get wallet id from path")
		return
	}

	var patchWalletRequest PatchWalletRequest

	if err := core_http_request.DecodeAndValidateRequest(r, &patchWalletRequest); err != nil {
		responseHandler.ErrorResponse(err, "decode and validate wallet patch")
		return
	}

	walletPatch := newWalletPatchFromRequest(patchWalletRequest)

	walletDomain, err := h.walletsService.PatchWallet(ctx, walletPatch, id)

	if err != nil {
		responseHandler.ErrorResponse(err, "failed patch wallet")
		return
	}

	response := PatchWalletResponse(NewWalletDTOResponse(walletDomain))

	responseHandler.JSONResponse(response, http.StatusOK)
}

func newWalletPatchFromRequest(request PatchWalletRequest) core_domain.WalletPatch {
	return core_domain.NewWalletPatch(
		request.Name.ToDomain(),
		request.Balance.ToDomain(),
		request.Currency.ToDomain(),
		request.Status.ToDomain(),
	)
}
