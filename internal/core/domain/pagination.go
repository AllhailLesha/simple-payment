package core_domain

import (
	"fmt"
	core_errors "simple-payment/internal/core/errros"
)

type Pagination struct {
	Limit  *int
	Offset *int
}

func NewPagination(limit *int, offset *int) Pagination {
	return Pagination{
		Limit:  limit,
		Offset: offset,
	}
}

func (p *Pagination) Validate() error {
	if p.Limit != nil && *p.Limit < 0 {
		return fmt.Errorf(
			"query param `limit` must be more then zero: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	if p.Offset != nil && *p.Offset < 0 {
		return fmt.Errorf(
			"query param `offset` must be more then zero: %w",
			core_errors.ErrInvalidArgument,
		)
	}

	return nil
}
