package main

func main() {
	// TODO: Вытащить данные из конфига

	// TODO: Создать контекст, который при получении сигналов SIGINT || SIGTERM
	// позволить обработать все согласно greceful shutdown

	// TODO: Инициализация логгера. Писать будем в stdout и в файл

	// TODO: Создать пулл соединений для PostgreSQL через библиотеку pgx

	// TODO: Ручное внедрение зависимостей DI
	// Repository -> Service -> Transport
	// Каждый из слоев будет знать только об интерфейсе нижележащего

	// TODO: Сбор http сервера с Middleware
	// ( CORS -> Request_id -> Logger -> Trace -> Panic )

	// TODO: Регистрация роутеров

	// TODO: запуск http серверера
}
