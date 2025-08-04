package entity

type ApplicationKeyHost struct {
	BaseEntityUuid
	ApplicationKeyID uint            `json:"application_key_id" gorm:"column:application_key_id"`
	ApplicationKey   *ApplicationKey `json:"application_key" gorm:"foreignKey:ApplicationKeyID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Ip               string          `json:"ip"`
}
