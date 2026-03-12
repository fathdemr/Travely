package models

import (
	"time"

	"gorm.io/gorm"
)

type ExpiredToken struct {
	ID          uint64    `json:"id" gorm:"primaryKey"`
	Token       string    `json:"token" gorm:"type:varchar(1024)"`
	ExpiredTime time.Time `json:"expired_date"` // tokenin gecerlilik suresinin sona erdigi son tarih.
	ContactID   string    `json:"contact_id"`
	BaseGuidRecordFields
}

func (e *ExpiredToken) BeforeCreate(tx *gorm.DB) error {
	return nil
}

func (e *ExpiredToken) BeforeSave(tx *gorm.DB) error {
	return nil
}
