package entity

type Scheduler struct {
	BaseEntity
	Tag         string `json:"tag" gorm:"column:tag;type:varchar(30);not null"`
	Code        string `json:"code" gorm:"column:code;type:varchar(50);not null;unique"`
	Name        string `json:"name" gorm:"column:name;type:varchar(100);not null"`
	Description string `json:"description" gorm:"column:description;type:text"`
	Cron        string `json:"cron" gorm:"column:cron;type:varchar(100);not null;comment:'Cron With Second'"`
	CronBackup  string `json:"-" gorm:"column:cron_backup;type:varchar(100);not null;comment:'Cron backup for Incidental changes'"`
	Activable
	Suspendable
}
