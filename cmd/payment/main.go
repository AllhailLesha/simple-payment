package main

import (
	"context"
	"fmt"
	"os/signal"
	core_config "simple-payment/internal/core/config"
	core_logger "simple-payment/internal/core/logger"
	core_pgx_pool "simple-payment/internal/core/repository/postgres-pool/pgx"
	core_http_middleware "simple-payment/internal/core/transport/http/middleware"
	core_http_server "simple-payment/internal/core/transport/http/server"
	ledger_postgres_repository "simple-payment/internal/features/ledger/repository/postgres"
	ledger_service "simple-payment/internal/features/ledger/service"
	ledger_transport_http "simple-payment/internal/features/ledger/transport/http"
	transactions_postgres_repository "simple-payment/internal/features/transactions/repository/postgres"
	transaction_service "simple-payment/internal/features/transactions/service"
	transactions_tranport_http "simple-payment/internal/features/transactions/transport/http"
	users_postgres_repository "simple-payment/internal/features/users/repository/postgres"
	users_service "simple-payment/internal/features/users/service"
	users_transport_http "simple-payment/internal/features/users/transport/http"
	wallets_postgres_repository "simple-payment/internal/features/wallets/repository/postgres"
	wallets_service "simple-payment/internal/features/wallets/service"
	wallets_transport_http "simple-payment/internal/features/wallets/transport/http"
	"syscall"
	"time"

	"go.uber.org/zap"
)

// @title Simple-payment on Golang
// @version 1.0
// @desctionption Payment Application REST API
// @host localhost:5050
// @basePath /api/v1
func main() {
	// Вытащить данные из конфига
	config := core_config.NewMustConfig()
	time.Local = config.TimeZone

	// Создать контекст, который при получении сигналов SIGINT || SIGTERM
	// позволить обработать все согласно greceful shutdown

	ctx, cancelCtx := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancelCtx()

	// Инициализация логгера. Писать будем в stdout и в файл
	loggerConfig := core_logger.NewConfigMust()
	logger, err := core_logger.NewLogger(loggerConfig)
	if err != nil {
		fmt.Println("create new logger: ", err)
	}

	logger.Info("<<< INITIALIZE LOGGER >>>")

	// Создать пулл соединений для PostgreSQL через библиотеку pgx
	postgresConfig := core_pgx_pool.NewConfigMust()
	postgresPool, err := core_pgx_pool.NewPool(ctx, postgresConfig)

	if err != nil {
		logger.Fatal("Failed to init postgres pool connection: ", zap.Error(err))
	}

	logger.Info("<<< INITIALIZE POSTGRES >>>")

	// Ручное внедрение зависимостей DI
	// Repository -> Service -> Transport
	// Каждый из слоев будет знать только об интерфейсе нижележащего

	// Users
	usersPostrgesRepository := users_postgres_repository.NewUsersRepository(postgresPool)
	usersService := users_service.NewUsersService(usersPostrgesRepository)
	usersTransportHTTP := users_transport_http.NewUserHTTPHandler(usersService)

	// Wallets
	walletsPostgresRepository := wallets_postgres_repository.NewWalletRepository(postgresPool)
	walletsService := wallets_service.NewWalletService(walletsPostgresRepository)
	walletsTransportHTTP := wallets_transport_http.NewWalletsHTTPHandler(walletsService)

	// Transactions
	transactionsPostgresRepository := transactions_postgres_repository.NewTransactionsRepository(postgresPool)
	transactionsService := transaction_service.NewTransactionService(transactionsPostgresRepository)
	transactionsTransportHTTP := transactions_tranport_http.NewTransactionHTTPHandler(transactionsService)

	// Ledger
	LedgerPostgresRepository := ledger_postgres_repository.NewLedgerRepository(postgresPool)
	ledgerService := ledger_service.NewLedgerService(LedgerPostgresRepository)
	ledgerTransportHTTP := ledger_transport_http.NewLedgerHTTPHandler(ledgerService)

	// Сбор http сервера с Middleware
	// ( CORS -> Request_id -> Logger -> Trace -> Panic )
	httpServerConfig := core_http_server.NewConfigMust()
	httpServer := core_http_server.NewHTTPServer(
		logger,
		httpServerConfig,
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Trace(),
		core_http_middleware.Panic(),
	)

	// Регистрация API v1 Роутера
	APIV1Router := core_http_server.NewAPIVersionRouter(core_http_server.APIVersionV1)
	APIV1Router.AddRoutes(usersTransportHTTP.Routes()...)
	APIV1Router.AddRoutes(walletsTransportHTTP.Routes()...)
	APIV1Router.AddRoutes(transactionsTransportHTTP.Routes()...)
	APIV1Router.AddRoutes(ledgerTransportHTTP.Routes()...)

	httpServer.RegisterAPIRouter(APIV1Router)

	// Swagger
	httpServer.RegisterSwagger()

	// Запуск http серверера
	if err := httpServer.Run(ctx); err != nil {
		logger.Error("Error while start HTTP server: ", zap.Error(err))
	}
}
