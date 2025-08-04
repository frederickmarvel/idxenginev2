package indodax

import (
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/dependencies/indodax/response"
)

type TradeParams struct {
	Pair          string  `json:"pair"`
	Type          string  `json:"type"` // "buy" or "sell"
	Price         float64 `json:"price,omitempty"`
	IDR           float64 `json:"idr,omitempty"`
	BTC           float64 `json:"btc,omitempty"`
	OrderType     string  `json:"order_type,omitempty"` // "limit" or "market"
	ClientOrderID string  `json:"client_order_id,omitempty"`
	TimeInForce   string  `json:"time_in_force,omitempty"` // "GTC" or "MOC"
}

type DepositHistoryResponse struct {
	Success bool                              `json:"success"`
	Data    map[string]map[string]interface{} `json:"data"`
}

type WithdrawalHistoryResponse struct {
	Success bool                              `json:"success"`
	Data    map[string]map[string]interface{} `json:"data"`
	Message string                            `json:"message,omitempty"`
	Debug   map[string]interface{}            `json:"debug,omitempty"`
}

type IndodaxClient interface {
	GetInfo() (*response.GetInfoResponse, error)
	GetTransactionHistory(start, end string) (*response.TransHistoryResponse, error)
	GetDepositHistory(start, end, pair string) (*DepositHistoryResponse, error)
	GetWithdrawalHistory(start, end, pair string) (*WithdrawalHistoryResponse, error)
	GetTradeHistory(pair string, count, fromID, endID *int, order string, since, end *int64, orderID *int) (*response.TradeHistoryResponse, error)
	GetOpenOrders(pair string) (*response.OpenOrdersResponse, error)
	GetOrderHistory(pair string, count, fromID, endID *int, order string, since, end *int64, orderID *int) (*response.OrderHistoryResponse, error)
	GetOrder(pair string, orderID int) (*response.GetOrderResponse, error)
	GetOrderByClientOrderID(clientOrderID string) (*response.GetOrderResponse, error)
	CancelOrder(pair string, orderID int, orderType, tradeType string) (*response.CancelOrderResponse, error)
	CancelOrderByClientOrderID(clientOrderID string) (*response.CancelOrderResponse, error)
	GetWithdrawFee(currency, network string) (*response.WithdrawFeeResponse, error)
	WithdrawCoin(currency, withdrawAddress string, withdrawAmount float64, requestID, network, withdrawMemo, withdrawInputMethod, withdrawUsername string) (*response.WithdrawCoinResponse, error)
	ListDownline(page, limit int) (*response.ListDownlineResponse, error)
	CheckDownline(email string) (*response.CheckDownlineResponse, error)
	CreateVoucher(amount float64, toEmail string) (*response.CreateVoucherResponse, error)
}
