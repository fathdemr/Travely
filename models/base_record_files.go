package models

import (
	"time"

	"gorm.io/gorm"
)

type BaseGuidRecordFields struct {
	CreatedAt        time.Time `json:"created_at,omitempty" gorm:""`                          // Oluşturulma Tarihi
	CreatedBy        string    `json:"created_by,omitempty" gorm:"type:varchar(36)"`          // Oluşturan Kullanıcı ID'si
	CreatedByName    string    `json:"created_by_name,omitempty" gorm:"type:varchar(255)"`    // Oluşturan Kullanıcı Adı
	CreatedIpAddress string    `json:"created_ip_address,omitempty" gorm:"type:varchar(255)"` // Oluşturan kullanıcının ip adresi
	UpdatedAt        time.Time `json:"updated_at,omitempty" gorm:""`                          // Güncellenme Tarihi
	UpdatedBy        string    `json:"updated_by,omitempty" gorm:"type:varchar(36)"`          // Güncelleyen Kullanıcı ID'si
	UpdatedByName    string    `json:"updated_by_name,omitempty" gorm:"type:varchar(255)"`    // Güncelleyen Kullanıcı Adı
	UpdatedIpAddress string    `json:"updated_ip_address,omitempty" gorm:"type:varchar(255)"` // Güncelleyen kullanıcının ip adresi
}

func (u *BaseGuidRecordFields) SelectBaseFields() (fields []string) {
	fields = []string{
		"created_at",
		"created_by",
		"created_by_name",
		"created_ip_address",
		"updated_at",
		"updated_by",
		"updated_by_name",
		"updated_ip_address",
	}
	return
}

func (u *BaseGuidRecordFields) SetCreatedUser(id string, name string, ipAddress string) {
	if u.CreatedAt.IsZero() {
		u.CreatedAt = time.Now()
		u.CreatedBy = id
		u.CreatedByName = name
		u.CreatedIpAddress = ipAddress
	}
}

func (u *BaseGuidRecordFields) SetUpdatedUser(id string, name string, ipAddress string) {
	u.UpdatedAt = time.Now()
	u.UpdatedBy = id
	u.UpdatedByName = name
	u.UpdatedIpAddress = ipAddress
}

func (u *BaseGuidRecordFields) SetDefaultBaseRecord(db *gorm.DB, tableName string, id interface{}) error {
	if id == "" {
		return nil
	}

	var old BaseGuidRecordFields

	if err := db.
		Table(tableName).
		Select("created_by, created_by_name, created_ip_address").
		Where("id = ?", id).
		Scan(&old).Error; err != nil {
		return err
	}
	u.SetCreatedUser(old.CreatedBy, old.CreatedByName, old.CreatedIpAddress)
	return nil
}
