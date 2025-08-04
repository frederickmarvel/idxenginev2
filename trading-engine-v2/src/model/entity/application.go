package entity

import (
	"github.com/google/uuid"
	"gitlab.com/dana-kripto-indonesia/go-sdk/datatype"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/model/types"
	"gorm.io/gorm"
)

type Application struct {
	BaseEntity
	Code                  string             `json:"code" gorm:"column:code;type:char(36);index;unique"`
	ServerKey             types.EncryptedAES `json:"server_key" gorm:"type:text"`
	ClientKey             types.EncryptedAES `json:"client_key" gorm:"type:text"`
	TotpFactor            int                `json:"totp_factor" gorm:"type:tinyint(3);not null;default:0"`
	Name                  string             `json:"name"`
	Attributes            datatype.MapJSON   `json:"attributes" gorm:"type:JSON"`
	VerificationUrl       string             `json:"verification_url" gorm:"type:text"`
	BonusVerificationUrl  string             `json:"bonus_verification_url" gorm:"type:text"`
	ChargeVerificationUrl string             `json:"charge_verification_url" gorm:"type:text"`
	CallbackUrl           string             `json:"callback_url" gorm:"type:text"`
	SuccessCallbackUrl    string             `json:"success_callback_url" gorm:"type:text"`
	FailCallbackUrl       string             `json:"fail_callback_url" gorm:"type:text"`
	VoidCallbackUrl       string             `json:"void_callback_url" gorm:"type:text"`
	Activable
	Suspendable
	HostIps []string `json:"host_ips" gorm:"-"`
	SoftDelete
}

func (m *Application) BeforeSave(tx *gorm.DB) (err error) {
	if m.Code == "" {
		m.Code = uuid.NewString()
	}
	m.ActiveSyncDate()
	m.SuspendSyncDate()
	return
}

func (m *Application) AfterFind(db *gorm.DB) (err error) {
	db.Model(&ApplicationHost{}).Where("application_id=?", m.ID).Pluck("ip", &m.HostIps)
	return
}
