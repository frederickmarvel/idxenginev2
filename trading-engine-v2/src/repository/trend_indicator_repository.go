package repository

import (
	"context"

	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/model/entity"
	"gorm.io/gorm"
)

type TrendIndicatorRepository interface {
	// Base repository operations
	StartTx(ctx context.Context, tx ...*gorm.DB) TrendIndicatorRepository
	CommitTx() error
	RollbackTx() error
	GetTx() *gorm.DB
	WithTx(tx *gorm.DB) TrendIndicatorRepository

	// CRUD operations
	Create(ctx context.Context, trendIndicator *entity.TrendIndicator) error
	GetLatest(ctx context.Context) (*entity.TrendIndicator, error)
	GetAll(ctx context.Context) ([]*entity.TrendIndicator, error)
}
