package repository

import (
	"context"
	"fmt"

	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/model/entity"
	"gorm.io/gorm"
)

// TrendIndicatorRepositoryImpl implements the TrendIndicatorRepository interface
type TrendIndicatorRepositoryImpl struct {
	db *gorm.DB
	tx *gorm.DB
}

// NewTrendIndicatorRepository creates a new TrendIndicatorRepository instance
func NewTrendIndicatorRepository(db *gorm.DB) TrendIndicatorRepository {
	return &TrendIndicatorRepositoryImpl{db: db}
}

// buildQuery returns the appropriate gorm.DB instance based on whether a transaction is in progress
func (r *TrendIndicatorRepositoryImpl) buildQuery() *gorm.DB {
	if r.tx != nil {
		return r.tx
	}
	return r.db
}

// StartTx starts a new transaction
func (r *TrendIndicatorRepositoryImpl) StartTx(ctx context.Context, tx ...*gorm.DB) TrendIndicatorRepository {
	if len(tx) > 0 {
		r.tx = tx[0]
	} else {
		r.tx = r.db.WithContext(ctx).Begin()
	}
	return r
}

// CommitTx commits the current transaction
func (r *TrendIndicatorRepositoryImpl) CommitTx() error {
	return r.buildQuery().Commit().Error
}

// RollbackTx rolls back the current transaction
func (r *TrendIndicatorRepositoryImpl) RollbackTx() error {
	return r.buildQuery().Rollback().Error
}

// GetTx returns the current transaction
func (r *TrendIndicatorRepositoryImpl) GetTx() *gorm.DB {
	return r.buildQuery()
}

// WithTx sets the transaction to use
func (r *TrendIndicatorRepositoryImpl) WithTx(tx *gorm.DB) TrendIndicatorRepository {
	r.tx = tx
	return r
}

// Create inserts a new trend indicator record into the database
func (r *TrendIndicatorRepositoryImpl) Create(ctx context.Context, trendIndicator *entity.TrendIndicator) error {
	err := r.buildQuery().WithContext(ctx).Create(trendIndicator).Error
	if err != nil {
		return fmt.Errorf("error creating trend indicator: %w", err)
	}
	return nil
}

// GetLatest retrieves the most recent trend indicator record
func (r *TrendIndicatorRepositoryImpl) GetLatest(ctx context.Context) (*entity.TrendIndicator, error) {
	var trendIndicator entity.TrendIndicator
	err := r.buildQuery().WithContext(ctx).Order("timestamp DESC").First(&trendIndicator).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("error getting latest trend indicator: %w", err)
	}
	return &trendIndicator, nil
}

// GetAll retrieves all trend indicator records
func (r *TrendIndicatorRepositoryImpl) GetAll(ctx context.Context) ([]*entity.TrendIndicator, error) {
	var trendIndicators []*entity.TrendIndicator
	err := r.buildQuery().WithContext(ctx).Order("timestamp DESC").Find(&trendIndicators).Error
	if err != nil {
		return nil, fmt.Errorf("error getting all trend indicators: %w", err)
	}
	return trendIndicators, nil
}
