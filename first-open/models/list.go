package models

import "time"

type List struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	Content    string    `json:"content"`
	Status     bool      `json:"status" gorm:"default:false"`
	CreateTime time.Time `json:"create_time"`
}
