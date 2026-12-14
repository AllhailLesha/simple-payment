package core_http_types

import (
	"encoding/json"
	core_domain "simple-payment/internal/core/domain"
)

type Nullable[T any] struct {
	core_domain.Nullable[T]
}

func (n *Nullable[T]) ToDomain() core_domain.Nullable[T] {
	return core_domain.Nullable[T]{
		Value: n.Value,
		Set:   n.Set,
	}
}

// UnmarshalJSON реализует encode/json.Unmarshal
// Вызывается json.Decode, когда поле присутствует в теле запроса
// Факт вызова (Set=true), означает что клиент намеренно передал это поле
func (n *Nullable[T]) UnmarshalJSON(b []byte) error {
	n.Set = true

	if string(b) == "null" {
		n.Value = nil
		return nil
	}

	var value T

	if err := json.Unmarshal(b, &value); err != nil {
		return err
	}

	n.Value = &value

	return nil
}
