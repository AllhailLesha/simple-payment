package core_http_request

import (
	"fmt"
	"net/http"
	core_errors "simple-payment/internal/core/errros"
	"strconv"
	"uuid"
)

func GetStringQueryParam(r *http.Request, key string) *string {
	param := r.URL.Query().Get(key)

	if param == "" {
		return nil
	}

	return &param
}

func GetIntQueryParam(r *http.Request, key string) (*int, error) {
	param := GetStringQueryParam(r, key)

	if param == nil {
		return nil, nil
	}

	val, err := strconv.Atoi(*param)

	if err != nil {
		return nil, fmt.Errorf(
			"failed convert query param key=%s with value=%v to int: %v:%w",
			key,
			param,
			err,
			core_errors.ErrInvalidArgument,
		)
	}

	return &val, nil
}

func GetUUIDQueryParam(r *http.Request, key string) (*uuid.UUID, error) {
	param := GetStringQueryParam(r, key)

	if param == nil {
		return nil, nil
	}

	val, err := uuid.Parse(*param)

	if err != nil {
		return nil, fmt.Errorf(
			"failed convers query param key=%s with value=%v to uuid: %v:%w",
			key,
			*param,
			err,
			core_errors.ErrInvalidArgument,
		)
	}

	return &val, nil
}
