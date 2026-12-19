package core_http_request

import (
	"fmt"
	"net/http"
	core_errors "simple-payment/internal/core/errros"
	"uuid"
)

func GetUUIDHeaderValue(r *http.Request, key string) (uuid.UUID, error) {
	value := r.Header.Get(key)

	if value == "" {
		return uuid.UUID{}, fmt.Errorf(
			"not Header:%s in Request: %w",
			key,
			core_errors.ErrInvalidArgument,
		)
	}

	id, err := uuid.Parse(value)

	if err != nil {
		return uuid.UUID{}, fmt.Errorf(
			"Header:%v value=%v is not valid uuid: %v, %w",
			key,
			value,
			err,
			core_errors.ErrInvalidArgument,
		)
	}

	return id, nil
}
