package users

import (
	"time"
)

// TODO add mod trim to all request structs
type CreateUserRequest struct {
	Username string `json:"username" validate:"required,min=4,max=30,username"`
}

type UserResponse struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"displayName"`
	AvatarUrl   *string   `json:"avatarUrl"`
	Bio         *string   `json:"bio"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type UpdateUserRequest struct {
	Username    *string `json:"username" mod:"trim" validate:"omitempty,min=4,max=30,username"`
	DisplayName *string `json:"displayName" mod:"trim" validate:"omitempty,min=1,max=50"`
	AvatarKey   *string `json:"avatarKey" mod:"trim" validate:"omitempty,max=255"`
	Bio         *string `json:"bio" mod:"trim" validate:"omitempty,max=200"`
}
