# Golang simple-payment
REST API приложение для эмуляции платежей

```bash
# Управление программой
make help
```

## Стек

| Компонент         | Технология                          |
|-------------------|-------------------------------------|
| Язык              | Go 1.27.4+                            |
| HTTP-фреймворк    | Стандартный `net/http` (без внешних фреймворков) |
| База данных       | PostgreSQL                          |
| Драйвер БД        | `jackc/pgx/v5`                      |
| Логгер            | `go.uber.org/zap`                   |
| Конфигурация      | `kelseyhightower/envconfig`         |
| Валидация         | `go-playground/validator/v10`       |
| Документация API  | Swagger (`swaggo/swag`)             |
| Миграции БД       | golang-migrate                      |
| Деплой            | Docker                              |

## Архитектура

Проект построен на **чистой архитектуре**
Каждая из фич (`users`, `wallets`, `transactions`, `ledger`) разделены на три слоя:

```
Transport (HTTP Handler)
      │   Декодирует запрос, вызывает сервис, формирует ответ
      ↓
Service (Business Logic)
      │   Валидация, оркестрация вызовов, доменная логика
      ↓
Repository (Data Access)
      └─  SQL-запросы к PostgreSQL, маппинг моделей

Domain (Core)
          Сущности, инварианты, бизнес-правила — без зависимостей
```

Ключевое отличие от обычной слоистой архитектуры — **инверсия зависимостей (DIP)**:
интерфейсы определяются не в реализующем слое, а в потребляющем.

- `UsersRepository` интерфейс живёт в пакете `users_service` — сервис владеет контрактом
- `UsersService` интерфейс живёт в пакете `users_transport_http` — транспорт владеет контрактом
- `domain` не импортирует ни один другой внутренний пакет — он полностью независим

**Dependency Injection** (ручная инъекция зависимостей) реализован в `cmd/payment/main.go`:
```
Repository → Service → HTTP Handler
```

## Структура проекта

```
.
├── cmd/
│   └── payment/
│       └── main.go              # Точка входа: инициализация и запуск
├── internal/
│   ├── core/                    # Общие компоненты, не зависящие от фич
│   │   ├── config/              # Общая конфигурация приложения
│   │   ├── domain/              # Доменные сущности: User, Wallet, Transactions, LedgerEntry, Nullable
│   │   ├── errors/              # Sentinel-ошибки: ErrNotFound, ErrConflict, ErrInvalidArgument
│   │   ├── logger/              # Структурированный логгер (zap) + паттерн «logger in context»
│   │   └── repository/
│   │       └── postgres-pool/   # Интерфейс пула + реализация на pgx
│   │   └── transport/http/
│   │       ├── middleware/      # CORS, RequestID, Logger, Trace, Panic
│   │       ├── request/         # Хелперы: декодирование тела, path/query параметры
│   │       ├── response/        # HTTPResponseHandler, ResponseWriter, ErrorResponse
│   │       ├── server/          # HTTPServer, APIVersionRouter, Route
│   │       └── types/           # Nullable[T] с UnmarshalJSON для PATCH-запросов
│   └── features/                # Бизнес-фичи приложения
│       ├── users/               # CRUD пользователей
|       ├── ledger/              # Операции связанные с историей переводов по счетам
│       ├── wallet/              # CRUD кошельков
│       └── transactions/        # Операции переводов
├── migrations/                  # SQL-миграции (golang-migrate)
├── docs/                        # Автогенерированная Swagger-документация
├── docker-compose.yaml          # Локальная инфраструктура (PostgreSQL, etc.)
├── postman_collection.json      # Коллекция запросов для Postman
└── Makefile                     # Удобные команды для разработки
```

---
## Локальный запуск

### Предварительные требования
- `Docker и Docker Compose`
- `Go 1.27.4+`
- `make`

```bash
# 1. Создать по примеру .env файл
cp .env.example .env

# 2. Выставить недостающие переменные окружения
code .env

# 3. Поднять окружение (PostgresSQL)
make env-up

# 4. Применить миграции БД
make migrate-up

# 5. Открыть порты сервисо окружения
make env-port-forward

# 6. Запустить локально приложение
make app-run
```

После запуска:
- Главная страница: `http://127.0.0.1:5050/`
- Swagger UI: `http://127.0.0.1:5050/swagger/`
- API доступен на `http://127.0.0.1:5050/api/v1/`

---

## Переменные окружения

| Переменная               | Описание                                      | Пример                                  |
|--------------------------|-----------------------------------------------|-----------------------------------------|
| `TIME_ZONE`              | Часовой пояс (IANA)                           | `Europe/Moscow`                         |
| `LOGGER_LEVEL`           | Уровень логирования                           | `DEBUG`                                 |
| `LOGGER_FOLDER`          | Директория для лог-файлов                     | `out/logs`                              |
| `POSTGRES_HOST`          | Хост PostgreSQL                               | `localhost`                             |
| `POSTGRES_PORT`          | Порт PostgreSQL                               | `5432`                                  |
| `POSTGRES_USER`          | Пользователь БД                               | `payment-test-user`                     |
| `POSTGRES_PASSWORD`      | Пароль БД                                     | `payment-test-password`                 |
| `POSTGRES_DB`            | Имя базы данных                               | `payment`                               |
| `POSTGRES_TIMEOUT`       | Таймаут запроса к БД                          | `5s`                                    |
| `HTTP_ADDR`              | Адрес и порт HTTP-сервера                     | `:5050`                                 |
| `HTTP_SHUTDOWN_TIMEOUT`  | Таймаут graceful shutdown                     | `30s`                                   |
| `HTTP_ALLOWED_ORIGINS`   | Разрешённые CORS origins (через запятую)      | `http://localhost:3000,null`            |
| `PROJECT_ROOT`           | Корень проекта для полных путей               | `/Users/MyUser/projects/golang-payment` |


## API

### Пользователи `/api/v1/users`

| Метод    | Путь               | Описание                         |
|----------|--------------------|----------------------------------|
| `POST`   | `/users`           | Создать пользователя             |
| `GET`    | `/users`           | Список пользователей (пагинация) |
| `GET`    | `/users/{id}`      | Получить пользователя по ID      |
| `PATCH`  | `/users/{id}`      | Частично обновить пользователя   |
| `DELETE` | `/users/{id}`      | Удалить пользователя             |

### Кошельки `/api/v1/wallets`

| Метод    | Путь                               | Описание                                             |
|----------|------------------------------------|------------------------------------------------------|
| `POST`   | `/wallets`                         | Создать кошелек                                      |
| `GET`    | `/wallets/`                        | Список кошельков по `user_id` ( + пагинация)         |
| `GET`    | `/wallets/{id}`                    | Получить кошелек по ID                               |
| `PATCH`  | `/wallets/{id}`                    | Частично обновить кошелек                            |
| `DELETE` | `/wallets/{id}`                    | Удалить кошелек                                      |

### Переводы `/api/v1/transactions`

| Метод    | Путь                | Описание                                                       |
|----------|---------------------|----------------------------------------------------------------|
| `POST`   | `/transactions`           | Создать перевод                                          |
| `GET`    | `/transactions/{id}`      | Получить перевод по ID                                   |

### Записьио переводе `/api/v1/ledger`

| Метод    | Путь                        | Описание                                                       |
|----------|-----------------------------|----------------------------------------------------------------|
| `GET`    | `/ledger`                   | Список переводов по `wallet_id` И/Или `transaction_id` ( + пагинация)                 |
| `GET`    | `/ledger/{id}`              | Получить перевод по ID                                         |


Полная интерактивная документация доступна в **Swagger UI** по адресу `/swagger/`.
