package core_http_middleware

import (
	"net/http"
	core_logger "simple-payment/internal/core/logger"
	core_http_response "simple-payment/internal/core/transport/http/response"
	"time"
	"uuid"

	"go.uber.org/zap"
)

var (
	requestHeader = "X-Request-ID"
)

// RequestID Middleware обеспечивает, что каждый http запрос
// будет иметь заголовок X-Request-ID
// Если нет, то мы генерируем новый
// Если в запросе присутствовал X-Request-ID, то используем его
func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get(requestHeader)

			if requestID == "" {
				requestID = uuid.New().String()
			}

			r.Header.Set(requestHeader, requestID)
			rw.Header().Set(requestHeader, requestID)

			next.ServeHTTP(rw, r)
		})
	}
}

// Logger Middleware прокидывает в каждый обработчик указатель на логгер.
// Так же логгер обогощается такими параметрами как:
// - request_id
// - url
func Logger(log *core_logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			requestId := r.Header.Get(requestHeader)

			l := log.With(
				zap.String("request_id", requestId),
				zap.String("url", r.URL.String()),
			)

			ctx := r.Context()
			ctxWithLogger := core_logger.ToContext(ctx, l)

			next.ServeHTTP(rw, r.WithContext(ctxWithLogger))
		})
	}
}

// Trace Middleware будет логгироавть начало и завершение HTTP запроса
// С каким методом пришел запрос и восколько
// С каким статус кодом, во сколько ушел запрос, и сколько времени потребовалось на запрос
func Trace() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			log := core_logger.FromContext(r.Context())

			before := time.Now()
			log.Info(
				">>> Income HTTP request",
				zap.String("http_method", r.Method),
				zap.Time("start", before.UTC()),
			)

			responseWriter := core_http_response.NewReponseWriter(rw)

			next.ServeHTTP(responseWriter, r)

			log.Info(
				"<<< done HTTP request",
				zap.Int("status_code", responseWriter.GetStatusCode()),
				zap.Time("end", time.Now().UTC()),
				zap.Duration("latency", time.Since(before)),
			)
		})
	}
}

/*
Panic -- Middleware для перехвата паник и возварта HTTP с 500.
Без этого при возникновении паники клиенту бы пришел пустой ответ
Использует defer + recover. Стандартный паттерн обработки panic в Go
*/
func Panic() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			logger := core_logger.FromContext(r.Context())

			responseHandler := core_http_response.NewHTTPResponseHandler(logger, rw)

			defer func() {
				if p := recover(); p != nil {
					responseHandler.PanicResponse(
						p,
						"during handle HTTP response request got unexpected panic",
					)
				}
			}()

			next.ServeHTTP(rw, r)
		})
	}
}
