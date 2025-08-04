package entity

import (
	"time"

	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/model/types"
	"gorm.io/gorm"
)

type ApplicationKey struct {
	BaseEntity
	ApplicationID uint               `json:"application_id" gorm:"column:application_id"`
	AccessKey     types.EncryptedAES `json:"access_key" gorm:"column:access_key"`
	Activable
	ExpiredAt *time.Time `json:"expired_at" gorm:"column:expired_at;type:timestamp;null"`
	HostIps   []string   `json:"host_ips" gorm:"-"`
}

func (m *ApplicationKey) BeforeSave(tx *gorm.DB) (err error) {
	m.ActiveSyncDate()
	return
}

func (m *ApplicationKey) AfterFind(db *gorm.DB) (err error) {
	db.Model(&ApplicationKeyHost{}).Where("application_key_id=?", m.ID).Pluck("ip", &m.HostIps)
	return
}
