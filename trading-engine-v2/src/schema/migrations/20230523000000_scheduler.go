package migrations

import (
	"database/sql"
	"time"

	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/database"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/model/entity"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddMigration(upScheduler, downScheduler)
}

func upScheduler(tx *sql.Tx) error {
	// This code is executed when the migration is applied.
	db := database.GetDB()
	err := db.Set("gorm:table_options", TABLE_OPTIONS).AutoMigrate(&entity.Scheduler{})
	if err != nil {
		return err
	}

	nwTime := time.Now()
	db.Create([]*entity.Scheduler{
		{
			Tag:         "main",
			Code:        "LOGCLEAN",
			Name:        "Clean old Log",
			Description: "Clean old log with SDK Service",
			Cron:        "0 0 0 * * *",
			CronBackup:  "0 0 0 * * *",
			Activable: entity.Activable{
				IsActive:    1,
				ActivatedAt: &nwTime,
			},
		},
	})

	return nil
}

func downScheduler(tx *sql.Tx) error {
	// This code is executed when the migration is rolled back.
	db := database.GetDB()
	err := db.Migrator().DropTable(&entity.Scheduler{})
	if err != nil {
		return err
	}
	return nil
}
