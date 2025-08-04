package migrations

import (
	"database/sql"

	"git.verzth.work/go/utils"
	"github.com/google/uuid"
	"github.com/pressly/goose/v3"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/database"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/model/entity"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/model/types"
)

func init() {
	goose.AddMigration(upApplication, downApplication)
}

func upApplication(tx *sql.Tx) error {
	// This code is executed when the migration is applied.
	db := database.GetDB()
	err := db.Set("gorm:table_options", TABLE_OPTIONS).AutoMigrate(
		&entity.Application{}, &entity.ApplicationHost{},
		&entity.ApplicationKey{}, &entity.ApplicationKeyHost{},
	)
	if err != nil {
		return err
	}

	db.Create([]*entity.Application{
		{
			BaseEntity: entity.BaseEntity{
				ID: 1,
			},
			Code:                  uuid.NewString(),
			ServerKey:             types.EncryptedAES(utils.RandString(32)),
			ClientKey:             types.EncryptedAES(utils.RandString(32)),
			Name:                  "App 1 - Test",
			Attributes:            nil,
			VerificationUrl:       "",
			BonusVerificationUrl:  "",
			ChargeVerificationUrl: "",
			CallbackUrl:           "",
			SuccessCallbackUrl:    "",
			FailCallbackUrl:       "",
			VoidCallbackUrl:       "",
			Activable: entity.Activable{
				IsActive: 1,
			},
		},
		{
			BaseEntity: entity.BaseEntity{
				ID: 2,
			},
			Code:                  uuid.NewString(),
			ServerKey:             types.EncryptedAES(utils.RandString(32)),
			ClientKey:             types.EncryptedAES(utils.RandString(32)),
			Name:                  "App 2 - Test",
			Attributes:            nil,
			VerificationUrl:       "",
			BonusVerificationUrl:  "",
			ChargeVerificationUrl: "",
			CallbackUrl:           "",
			SuccessCallbackUrl:    "",
			FailCallbackUrl:       "",
			VoidCallbackUrl:       "",
			Activable: entity.Activable{
				IsActive: 1,
			},
		},
		{
			BaseEntity: entity.BaseEntity{
				ID: 3,
			},
			Code:                  uuid.NewString(),
			ServerKey:             types.EncryptedAES(utils.RandString(32)),
			ClientKey:             types.EncryptedAES(utils.RandString(32)),
			Name:                  "App 3 - Test No Host Configure",
			Attributes:            nil,
			VerificationUrl:       "",
			BonusVerificationUrl:  "",
			ChargeVerificationUrl: "",
			CallbackUrl:           "",
			SuccessCallbackUrl:    "",
			FailCallbackUrl:       "",
			VoidCallbackUrl:       "",
			Activable: entity.Activable{
				IsActive: 1,
			},
		},
	})

	db.Create([]*entity.ApplicationHost{
		{
			ApplicationID: 1,
			Ip:            "*",
		},
		{
			ApplicationID: 2,
			Ip:            "*",
		},
	})

	return nil
}

func downApplication(tx *sql.Tx) error {
	// This code is executed when the migration is rolled back.
	db := database.GetDB()
	err := db.Migrator().DropTable(
		&entity.Application{}, &entity.ApplicationHost{},
		&entity.ApplicationKey{}, &entity.ApplicationKeyHost{},
	)
	if err != nil {
		return err
	}
	return nil
}
