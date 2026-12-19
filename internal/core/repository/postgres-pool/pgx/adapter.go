package core_pgx_pool

import (
	"context"
	"errors"
	"fmt"
	core_postgres_pool "simple-payment/internal/core/repository/postgres-pool"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// pgxRows оборачивает pgx.Rows для реализации интерфейса core_postgres_pool.Rows.
// Встраивание pgx.Rows даёт все методы (Next, Close, Err, Scan).
type pgxRows struct {
	pgx.Rows
}

// pgxRow оборачивает pgx.Row для реализации интерфейса core_postgres_pool.Row.
// Переопределяем Scan, чтобы преобразовывать pgx-ошибки в наши типизированные ошибки.
type pgxRow struct {
	pgx.Row
}

// Scan вызывает оригинальный pgx Scan и преобразует ошибки через mapErrors.
func (r pgxRow) Scan(dest ...any) error {
	err := r.Row.Scan(dest...)
	if err != nil {
		return mapErrors(err)
	}

	return nil
}

// pgxCommandTag оборачивает pgconn.CommandTag для реализации интерфейса CommandTag.
type pgxCommandTag struct {
	pgconn.CommandTag
}

// mapErrors преобразует специфические ошибки pgx в типизированные ошибки пакета pool.
func mapErrors(err error) error {
	const (
		// Код PostgreSQL для ошибки нарушения внешнего ключа.
		pgxViolatesForeignKeyErrorCode = "23503"
	)

	// pgx.ErrNoRows → наш ErrNoRows (запись не найдена)
	if errors.Is(err, pgx.ErrNoRows) {
		return core_postgres_pool.ErrNoRows
	}

	// Проверяем, является ли ошибка структурированной PostgreSQL-ошибкой.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == pgxViolatesForeignKeyErrorCode {
			return fmt.Errorf(
				"%v: %w",
				err,
				core_postgres_pool.ErrViolatesForeignKey,
			)
		}
	}

	// Все остальные ошибки оборачиваем в ErrUnknown.
	return fmt.Errorf(
		"%v: %w",
		err,
		core_postgres_pool.ErrUnknown,
	)
}

type pgxTx struct {
	pgx.Tx
}

func (tx pgxTx) Rollback(ctx context.Context) error {
	if err := tx.Tx.Rollback(ctx); err != nil {
		return err
	}

	return nil
}

func (tx pgxTx) Commit(ctx context.Context) error {
	if err := tx.Tx.Commit(ctx); err != nil {
		return err
	}

	return nil
}

func (tx pgxTx) QueryRow(
	ctx context.Context,
	sql string,
	args ...any,
) core_postgres_pool.Row {
	return pgxRow{tx.Tx.QueryRow(ctx, sql, args...)}
}

func (tx pgxTx) Exec(
	ctx context.Context,
	sql string,
	arguments ...any,
) (core_postgres_pool.CommandTag, error) {
	cmdTag, err := tx.Tx.Exec(ctx, sql, arguments...)

	if err != nil {
		return pgxCommandTag{}, err
	}

	return pgxCommandTag{cmdTag}, nil
}

func (tx pgxTx) Query(
	ctx context.Context,
	sql string,
	args ...any,
) (core_postgres_pool.Rows, error) {
	rows, err := tx.Tx.Query(ctx, sql, args...)

	if err != nil {
		return pgxRows{}, err
	}

	return pgxRows{rows}, nil
}
