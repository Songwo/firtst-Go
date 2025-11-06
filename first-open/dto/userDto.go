package dto

import "time"

type UserLoginRequest struct {
	UserName string `json:"user_name" binding:"required,min=3,max=20"`
	Password string `json:"password" binding:"required,min=6,max=32"`
}

type UserStatusRequest struct {
	ID     uint `json:"id" binding:"required"`
	Status bool `json:"status"`
}

type UserRegisterRequest struct {
	UserName    string `json:"user_name"`
	Password    string `json:"password"`
	Role        string `json:"role"`
	Email       string `json:"email"`
	PhoneNumber string `json:"phone_number"`
}

type UserUpdatesRequest struct {
	ID          uint   `json:"id" binding:"required"`
	UserName    string `json:"user_name" binding:"omitempty,min=3,max=20"`
	Email       string `json:"email" binding:"omitempty,email"`
	PhoneNumber string `json:"phone_number" binding:"omitempty,len=11"`
}

// ----------- Response -------------
type UserProfileResponse struct {
	UserName    string    `json:"user_name"`
	Role        string    `json:"role"`
	Email       string    `json:"email"`
	PhoneNumber string    `json:"phone_number"`
	CreateTime  time.Time `json:"create_time"`
	UpdateTime  time.Time `json:"update_time"`
	Status      bool      `json:"status"`
}
