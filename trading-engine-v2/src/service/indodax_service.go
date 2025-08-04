package service

import (
	"context"

	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/params"
)

// CombinedResult represents a single combined result record
type CombinedResult struct {
	OrderID             string `json:"orderId"`
	Type                string `json:"type"`
	TotalAmount         string `json:"totalAmount"`
	TotalFee            string `json:"totalFee"`
	AveragePrice        string `json:"averagePrice"`
	TransactionDateTime string `json:"transactionDateTime"`
	TradeIDs            string `json:"tradeIds"`
	Status              string `json:"status"`
}

// CombinedHistoryData represents the data structure for combined history
type CombinedHistoryData struct {
	Pair    string           `json:"pair"`
	Results []CombinedResult `json:"results"`
}

// CombinedHistoryResponse represents the full response structure
type CombinedHistoryResponse struct {
	Success bool                 `json:"success"`
	Data    *CombinedHistoryData `json:"data,omitempty"`
}

// IndodaxService interface defines methods for Indodax operations
type IndodaxService interface {
	CombinedHistory(ctx context.Context, params params.CombinedHistoryParams) (*CombinedHistoryResponse, error, []error)
}
