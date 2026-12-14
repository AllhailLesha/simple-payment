package core_domain

import (
	"fmt"
	core_errors "simple-payment/internal/core/errros"
	"time"
	"uuid"
)

type User struct {
	Id        uuid.UUID
	Version   int64
	Name      string
	CreatedAt time.Time
}

func CreateUser(name string) User {
	var (
		id      = uuid.New()
		version = int64(1)
	)

	return User{
		Id:        id,
		Version:   version,
		Name:      name,
		CreatedAt: time.Now().UTC(),
	}
}

func (u *User) Validate() error {
	nameLen := len([]rune(u.Name))

	if nameLen < 1 && nameLen > 255 {
		return fmt.Errorf(
			"Current user `name` = %d. User `name` len must be between 1 and 255: %w",
			nameLen,
			core_errors.ErrInvalidArgument,
		)
	}

	return nil
}

func (u *User) ApplyPatch(p UserPatch) error {
	if err := p.Validate(); err != nil {
		return fmt.Errorf("failed validate patch user: %w", err)
	}

	tmp := *u

	if p.Name.Set {
		tmp.Name = *p.Name.Value
	}

	if err := tmp.Validate(); err != nil {
		return fmt.Errorf("failed validate patched user: %w", err)
	}

	*u = tmp

	return nil
}

type UserPatch struct {
	Name Nullable[string]
}

func NewUserPatch(name Nullable[string]) UserPatch {
	return UserPatch{
		Name: name,
	}
}

func (p *UserPatch) Validate() error {
	if p.Name.Set && p.Name.Value == nil {
		return fmt.Errorf(
			"Field `name` can't be null",
			core_errors.ErrInvalidArgument,
		)
	}

	return nil
}
