package core_domain

import (
	"time"
	"uuid"
)

type User struct {
	Id        uuid.UUID
	Version   int
	Name      string
	CreatedAt time.Time
}
