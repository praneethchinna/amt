package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	FirstName    string    `gorm:"column:firstname;type:varchar(100);not null"`
	LastName     string    `gorm:"column:lastname;type:varchar(100);not null"`
	Email        string    `gorm:"type:varchar(100);unique;not null"`
	PhoneNumber  string    `gorm:"column:phonenumber;type:varchar(15);unique;not null"`
	ProfilePhoto string    `gorm:"column:profileimage;type:text"`
	CreatedAt    time.Time `gorm:"column:createdtime;autoCreateTime"`
	UpdatedAt    time.Time `gorm:"column:updatedtime;autoUpdateTime"`
}
