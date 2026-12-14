package core_http_request

import (
	"fmt"
	"net/http"
	core_errors "simple-payment/internal/core/errros"
	"uuid"
)

func GetUUIDPathValue(r *http.Request, key string) (uuid.UUID, error) {
	pathValue := r.PathValue(key)

	if pathValue == "" {
		return uuid.UUID{}, fmt.Errorf(
			"not path value by key=%s: %w",
			key,
			core_errors.ErrInvalidArgument,
		)
	}

	id, err := uuid.Parse(pathValue)

	if err != nil {
		return uuid.UUID{}, fmt.Errorf(
			"path value=%s by key=%s is not valid uuid: %v:%w",
			pathValue,
			key,
			err,
			core_errors.ErrInvalidArgument,
		)
	}

	return id, nil
}
