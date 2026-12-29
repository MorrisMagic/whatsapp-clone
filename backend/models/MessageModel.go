package models

import "gorm.io/gorm"

type Message struct {
	gorm.Model
	Content    string `gorm:"type:text;not null"json:"content"`
	SenderID   uint   `gorm:"not null;index"json:"sender_id"`
	ReceiverID uint   `gorm:"not null;index"json:"receiver_id"`
}
