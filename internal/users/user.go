package users

import (
	"time"
)

type User struct {
	ID          string
	Username    string
	DisplayName string
	AvatarUrl   *string
	Bio         *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
