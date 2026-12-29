package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username     string `gorm:UniqueIndex;not null`
	PasswordHash string `gorm:not null json:"-"`
	Email        string `gorm:UniqueIndex;not null`
}
