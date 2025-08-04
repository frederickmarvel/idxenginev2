package migrations

import (
	"context"
	"database/sql"
	"github.com/pressly/goose/v3"
	"github.com/shopspring/decimal"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/database"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/model/entity"
	"time"
)

func init() {
	goose.AddMigrationContext(upTrend, downTrend)
}

func upTrend(ctx context.Context, tx *sql.Tx) error {
	db := database.GetDB()
	err := db.Set("gorm:table_options", TABLE_OPTIONS).AutoMigrate(&entity.TrendIndicator{})
	if err != nil {
		return err
	}

	// Add an initial record
	now := time.Now()
	initRecord := entity.TrendIndicator{
		BitcoinTrend:  decimal.NewFromInt(0),
		EthereumTrend: decimal.NewFromInt(0),
		SolanaTrend:   decimal.NewFromInt(0),
		Timestamp:     now,
	}

	// Set CreatedBy fields
	initRecord.CreatedBy = "system"
	initRecord.CreatedByID = "0"
	initRecord.UpdatedBy = "system"
	initRecord.UpdatedByID = "0"

	return db.Create(&initRecord).Error
}

func downTrend(ctx context.Context, tx *sql.Tx) error {
	db := database.GetDB()
	return db.Migrator().DropTable(&entity.TrendIndicator{})
}
