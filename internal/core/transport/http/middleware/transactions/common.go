package core_http_transaction_middleware

import (
	"context"
	"fmt"
	"net/http"
	core_errors "simple-payment/internal/core/errros"
	core_logger "simple-payment/internal/core/logger"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"
	core_http_middleware "simple-payment/internal/core/transport/http/middleware"
	core_http_request "simple-payment/internal/core/transport/http/request"
	core_http_response "simple-payment/internal/core/transport/http/response"
)

const (
	idemponcyHeaderKey = "Idempotency-Key"
)

func TransactionIdemponcy(pool core_postgres_pool.Pool) core_http_middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			logger := core_logger.FromContext(ctx)
			responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

			// Проверка наличия Header: Idempotency-Key

			idemponcy, err := core_http_request.GetUUIDHeaderValue(r, idemponcyHeaderKey)

			if err != nil {
				responseHandler.ErrorResponse(err, "Get Idempotency-Key value")
				return
			}

			// Про наличия записи с переданным Idempotency-Key

			ctx, cancel := context.WithTimeout(ctx, pool.OpTimeout())
			defer cancel()

			query := `
			SELECT EXISTS(SELECT 1 FROM payment.transactions WHERE idempotency_key=$1)
			`

			var exists bool
			if err := pool.QueryRow(ctx, query, idemponcy).Scan(&exists); err != nil {
				responseHandler.ErrorResponse(err, "scan error")
				return
			}

			if exists {
				responseHandler.ErrorResponse(
					core_errors.ErrConflict,
					fmt.Sprintf("Transaction with idempotency key=%v already exists", idemponcy),
				)

				return
			}

			next.ServeHTTP(rw, r)
		})
	}
}
