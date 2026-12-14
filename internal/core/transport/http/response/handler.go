package core_http_response

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	core_errors "simple-payment/internal/core/errros"
	core_logger "simple-payment/internal/core/logger"

	"go.uber.org/zap"
)

type HTTPResponseHandler struct {
	log *core_logger.Logger
	rw  http.ResponseWriter
}

func NewHTTPResponseHandler(log *core_logger.Logger, rw http.ResponseWriter) *HTTPResponseHandler {
	return &HTTPResponseHandler{
		log: log,
		rw:  rw,
	}
}

// JSONResponse -- сериализует responseBody в json, и записывает переданный статус код
func (h *HTTPResponseHandler) JSONResponse(responseBody any, statusCode int) {
	h.rw.WriteHeader(statusCode)

	if err := json.NewEncoder(h.rw).Encode(responseBody); err != nil {
		h.log.Error("Write HTTP response: %w", zap.Error(err))
	}
}

func (h *HTTPResponseHandler) NoContentResponse() {
	h.rw.WriteHeader(http.StatusNoContent)
}

// PanicResponse -- формирует ответ со статус кодом 500 при перехвате паники
// Перехват паники происходит в Middleware PanicMiddleware
func (h *HTTPResponseHandler) PanicResponse(p any, msg string) {
	statusCode := http.StatusInternalServerError
	err := fmt.Errorf("unexpected panic: %v", p)

	h.log.Error(msg, zap.Error(err))

	h.errorResponse(err, msg, statusCode)
}

// ErrorResponse -- траснслирует core ошибки в HTTP-статус через error.Is()
//
// Маппинг:
//   - ErrNotFound -> 404
//   - ErrInvalidArgument -> 400
//   - ErrConflitc -> 409
//   - остальные ошибки -> 500
//
// Каждый тип логируем на своем уровне (Error, Warn, Debug)
func (h *HTTPResponseHandler) ErrorResponse(
	err error,
	msg string,
) {
	var (
		statusCode int
		logFunc    func(string, ...zap.Field)
	)

	switch {
	case errors.Is(err, core_errors.ErrNotFound):
		logFunc = h.log.Debug
		statusCode = http.StatusNotFound
	case errors.Is(err, core_errors.ErrInvalidArgument):
		logFunc = h.log.Warn
		statusCode = http.StatusBadRequest
	case errors.Is(err, core_errors.ErrConflict):
		logFunc = h.log.Warn
		statusCode = http.StatusConflict
	default:
		logFunc = h.log.Error
		statusCode = http.StatusInternalServerError
	}

	logFunc(msg, zap.Error(err))

	h.errorResponse(err, msg, statusCode)
}

// Метод, который собирает ошибки в структуру ErrorResponse,
// и сереализует ответ через JSONResponse
func (h *HTTPResponseHandler) errorResponse(
	err error,
	msg string,
	statusCode int,
) {
	response := ErrorResponse{
		Error: err.Error(),
		Msg:   msg,
	}

	h.JSONResponse(response, statusCode)
}
