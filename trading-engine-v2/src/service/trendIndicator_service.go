package service

import (
	"context"

	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/model/entity"
)

// TrendIndicatorService defines the interface for trend indicator business logic
type TrendIndicatorService interface {
	// Update fetches new market data and calculates trend indicators
	Update(ctx context.Context) (*entity.TrendIndicator, error, []ParamError)

	// GetLatest retrieves the most recent trend indicator
	GetLatest(ctx context.Context) (*entity.TrendIndicator, error, []ParamError)
}
