package core_http_response

import (
	"encoding/json"
	"fmt"
	"net/http"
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

func (h *HTTPResponseHandler) JSONResponse(responseBody any, statusCode int) {
	h.rw.WriteHeader(statusCode)

	if err := json.NewEncoder(h.rw).Encode(responseBody); err != nil {
		h.log.Error("Write HTTP response: %w", zap.Error(err))
	}
}

func (h *HTTPResponseHandler) PanicResponse(p any, msg string) {
	statusCode := http.StatusInternalServerError
	err := fmt.Errorf("unexpected panic: %v", p)

	h.log.Error(msg, zap.Error(err))

	h.errorResponse(err, msg, statusCode)
}

func (h *HTTPResponseHandler) errorResponse(
	err error,
	msg string,
	statusCode int,
) {
	response := ErrorResponse{
		Error: err,
		Msg:   msg,
	}

	h.JSONResponse(response, statusCode)
}
