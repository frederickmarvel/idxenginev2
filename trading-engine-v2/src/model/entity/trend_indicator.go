package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

type TrendIndicator struct {
	BaseEntity
	BitcoinTrend  decimal.Decimal `json:"bitcoin_trend" gorm:"column:bitcoin_trend;type:decimal(64,15)"`
	EthereumTrend decimal.Decimal `json:"ethereum_trend" gorm:"column:ethereum_trend;type:decimal(64,15)"`
	SolanaTrend   decimal.Decimal `json:"solana_trend" gorm:"column:solana_trend;type:decimal(64,15)"`
	Timestamp     time.Time       `json:"timestamp" gorm:"column:timestamp;type:timestamp"`
}

func (TrendIndicator) TableName() string {
	return "trend_indicator"
}
