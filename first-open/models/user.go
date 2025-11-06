package models

import "time"

type User struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	UserName    string    `json:"user_name"`
	Password    string    `json:"password"`
	Role        string    `json:"role"`
	Email       string    `json:"email"`
	PhoneNumber string    `json:"phone_number"`
	CreateTime  time.Time `json:"create_time"`
	UpdateTime  time.Time `json:"update_time"`
	Status      bool      `json:"status"`
}
