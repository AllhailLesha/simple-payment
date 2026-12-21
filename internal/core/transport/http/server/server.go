package core_http_server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"simple-payment/docs"
	core_logger "simple-payment/internal/core/logger"
	core_http_middleware "simple-payment/internal/core/transport/http/middleware"

	httpSwagger "github.com/swaggo/http-swagger/v2"

	"go.uber.org/zap"
)

type HTTPServer struct {
	mux    *http.ServeMux
	log    *core_logger.Logger
	config Config

	middleware []core_http_middleware.Middleware
}

func NewHTTPServer(log *core_logger.Logger, config Config, m ...core_http_middleware.Middleware) *HTTPServer {
	return &HTTPServer{
		mux:    http.NewServeMux(),
		log:    log,
		config: config,

		middleware: m,
	}
}

func (s *HTTPServer) Run(ctx context.Context) error {
	// Регистрация Middleware
	mux := core_http_middleware.ChainMiddleware(s.mux, s.middleware...)

	server := http.Server{
		Addr:    s.config.Addr,
		Handler: mux,
	}

	ch := make(chan error, 1)

	go func() {
		defer close(ch)

		s.log.Info("Start HTTP Server: ", zap.String("addr", server.Addr))

		err := server.ListenAndServe()

		if !errors.Is(err, http.ErrServerClosed) {
			ch <- err
		}
	}()

	select {
	case err := <-ch:
		// Сервер завершил свою работу с ошибкой
		if err != nil {
			return fmt.Errorf("Listen and serve HTTP: %w", err)
		}
	case <-ctx.Done():
		// Сигнал завершения работы программы. Выполняем graceful shutdown
		s.log.Warn("Shutdown HTTP server")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.config.ShutDownTimeout)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()

			return fmt.Errorf("Shutdown http server: %w", err)
		}

		s.log.Warn("HTTP server stopped")
	}

	return nil
}

func (s *HTTPServer) RegisterAPIRouter(
	apiRouter ...*APIVersionRouter,
) {
	for _, router := range apiRouter {
		handlers := router.Handlers()

		for pattern, handler := range handlers {
			s.mux.Handle(pattern, handler)
		}
	}
}

func (s *HTTPServer) RegisterSwagger() {
	s.mux.Handle(
		"/swagger/",
		httpSwagger.Handler(
			httpSwagger.URL("/swagger/doc.json"),
		),
	)

	s.mux.HandleFunc(
		"/swagger/doc.json",
		func(rw http.ResponseWriter, r *http.Request) {
			rw.Header().Set("Content-type", "application/json")
			rw.WriteHeader(http.StatusOK)
			_, _ = rw.Write([]byte(docs.SwaggerInfo.ReadDoc()))
		},
	)
}
