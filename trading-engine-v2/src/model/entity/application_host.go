package entity

type ApplicationHost struct {
	BaseEntityUuid
	ApplicationID uint   `json:"application_id" gorm:"column:application_id"`
	Ip            string `json:"ip"`
}
