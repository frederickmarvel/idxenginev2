package response

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Base response structure for all API calls
type BaseResponse struct {
	Success   int    `json:"success"`
	Error     string `json:"error,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
}

// GetInfo response
type GetInfoResponse struct {
	BaseResponse
	Return *GetInfoReturn `json:"return,omitempty"`
}

type GetInfoReturn struct {
	ServerTime         int64                  `json:"server_time"`
	Balance            map[string]interface{} `json:"balance"`
	BalanceHold        map[string]interface{} `json:"balance_hold"`
	Address            map[string]string      `json:"address"`
	Network            map[string]interface{} `json:"network"`
	MemoIsRequired     map[string]interface{} `json:"memo_is_required"`
	UserID             string                 `json:"user_id"`
	Name               string                 `json:"name"`
	Email              string                 `json:"email"`
	ProfilePicture     *string                `json:"profile_picture"`
	VerificationStatus string                 `json:"verification_status"`
	GauthEnable        bool                   `json:"gauth_enable"`
	WithdrawStatus     int                    `json:"withdraw_status"`
}

// Transaction History response
type TransHistoryResponse struct {
	BaseResponse
	Return *TransHistoryReturn `json:"return,omitempty"`
}

type TransHistoryReturn struct {
	Withdraw map[string][]TransactionRecord `json:"withdraw"`
	Deposit  map[string][]TransactionRecord `json:"deposit"`
}

type TransactionRecord struct {
	Status      string `json:"status"`
	Type        string `json:"type,omitempty"`
	RP          string `json:"rp,omitempty"`
	Fee         string `json:"fee"`
	Amount      string `json:"amount"`
	SubmitTime  string `json:"submit_time"`
	SuccessTime string `json:"success_time"`
	WithdrawID  string `json:"withdraw_id,omitempty"`
	DepositID   string `json:"deposit_id,omitempty"`
	TX          string `json:"tx"`
	// For crypto transactions
	BTC string `json:"btc,omitempty"`
	ETH string `json:"eth,omitempty"`
	// Add other crypto fields as needed
}

// Trade response
type TradeResponse struct {
	BaseResponse
	Return *TradeReturn `json:"return,omitempty"`
}

type TradeReturn struct {
	ReceiveBTC    string `json:"receive_btc"`
	SpendRP       int64  `json:"spend_rp"`
	Fee           int64  `json:"fee"`
	RemainRP      int64  `json:"remain_rp"`
	OrderID       int64  `json:"order_id"`
	ClientOrderID string `json:"client_order_id,omitempty"`
}

// Trade History response
type TradeHistoryResponse struct {
	BaseResponse
	Return *TradeHistoryReturn `json:"return,omitempty"`
}

type TradeHistoryReturn struct {
	Trades []TradeRecord `json:"trades"`
}

type TradeRecord struct {
	TradeID       string `json:"trade_id"`
	OrderID       string `json:"order_id"`
	Type          string `json:"type"`
	BTC           string `json:"btc"`
	Price         string `json:"price"`
	Fee           string `json:"fee"`
	TradeTime     string `json:"trade_time"`
	ClientOrderID string `json:"client_order_id,omitempty"`
	Currency      string `json:"currency,omitempty"`
	// Additional fields for other currencies
	Extra map[string]interface{} `json:"-"`
}

// GetCurrencyAmount extracts the currency amount from the trade record
func (tr *TradeRecord) GetCurrencyAmount(pair string) (string, error) {
	// Extract currency from pair (e.g., "btc_idr" -> "btc")
	if pair == "" {
		return tr.BTC, nil // Default to BTC field
	}

	currency := strings.Split(strings.ToLower(pair), "_")[0]

	// For BTC pairs, use the BTC field
	if currency == "btc" {
		return tr.BTC, nil
	}

	// For other currencies, we would need to use reflection or a map
	// For now, return BTC as fallback
	return tr.BTC, nil
}

// UnmarshalJSON custom unmarshaling to handle dynamic currency fields
func (tr *TradeRecord) UnmarshalJSON(data []byte) error {
	// First unmarshal into a temporary map to capture all fields
	var temp map[string]interface{}
	if err := json.Unmarshal(data, &temp); err != nil {
		return err
	}

	// Map known fields
	if v, ok := temp["trade_id"].(string); ok {
		tr.TradeID = v
	}
	if v, ok := temp["order_id"].(string); ok {
		tr.OrderID = v
	}
	if v, ok := temp["type"].(string); ok {
		tr.Type = v
	}
	if v, ok := temp["btc"].(string); ok {
		tr.BTC = v
	}
	if v, ok := temp["price"].(string); ok {
		tr.Price = v
	}
	if v, ok := temp["fee"].(string); ok {
		tr.Fee = v
	}
	if v, ok := temp["trade_time"].(string); ok {
		tr.TradeTime = v
	}
	if v, ok := temp["client_order_id"].(string); ok {
		tr.ClientOrderID = v
	}
	if v, ok := temp["currency"].(string); ok {
		tr.Currency = v
	}

	// Store remaining fields in Extra map
	tr.Extra = make(map[string]interface{})
	knownFields := map[string]bool{
		"trade_id": true, "order_id": true, "type": true, "btc": true,
		"price": true, "fee": true, "trade_time": true, "client_order_id": true, "currency": true,
	}

	for k, v := range temp {
		if !knownFields[k] {
			tr.Extra[k] = v
		}
	}

	return nil
}

// Open Orders response
type OpenOrdersResponse struct {
	BaseResponse
	Return *OpenOrdersReturn `json:"return,omitempty"`
}

type OpenOrdersReturn struct {
	Orders interface{} `json:"orders"` // Can be []Order or map[string][]Order
}

// For when pair is specified
type OpenOrdersWithPair struct {
	Orders []Order `json:"orders"`
}

// For when pair is not specified
type OpenOrdersWithoutPair struct {
	Orders map[string][]Order `json:"orders"`
}

type Order struct {
	OrderID       string `json:"order_id"`
	ClientOrderID string `json:"client_order_id,omitempty"`
	SubmitTime    string `json:"submit_time"`
	Price         string `json:"price"`
	Type          string `json:"type"`
	OrderType     string `json:"order_type"`
	OrderBTC      string `json:"order_btc,omitempty"`
	RemainBTC     string `json:"remain_btc,omitempty"`
	OrderIDR      string `json:"order_idr,omitempty"`
	RemainIDR     string `json:"remain_idr,omitempty"`
}

// Order History response
type OrderHistoryResponse struct {
	BaseResponse
	Return *OrderHistoryReturn `json:"return,omitempty"`
}

type OrderHistoryReturn struct {
	Orders []OrderHistoryRecord `json:"orders"`
}

type OrderHistoryRecord struct {
	OrderID       string `json:"order_id"`
	ClientOrderID string `json:"client_order_id,omitempty"`
	Type          string `json:"type"`
	Price         string `json:"price"`
	SubmitTime    string `json:"submit_time"`
	FinishTime    string `json:"finish_time"`
	Status        string `json:"status"`
	OrderIDR      string `json:"order_idr,omitempty"`
	RemainIDR     string `json:"remain_idr,omitempty"`
	OrderBTC      string `json:"order_btc,omitempty"`
	RemainBTC     string `json:"remain_btc,omitempty"`
}

// Get Order response
type GetOrderResponse struct {
	BaseResponse
	Return *GetOrderReturn `json:"return,omitempty"`
}

type GetOrderReturn struct {
	Order OrderDetail `json:"order"`
}

type OrderDetail struct {
	OrderID       string `json:"order_id"`
	ClientOrderID string `json:"client_order_id,omitempty"`
	Price         string `json:"price"`
	Type          string `json:"type"`
	OrderRP       string `json:"order_rp,omitempty"`
	RemainRP      string `json:"remain_rp,omitempty"`
	SubmitTime    string `json:"submit_time"`
	FinishTime    string `json:"finish_time"`
	Status        string `json:"status"`
	ReceiveIDR    string `json:"receive_idr,omitempty"`
	RefundIDR     string `json:"refund_idr,omitempty"`
}

// Cancel Order response
type CancelOrderResponse struct {
	BaseResponse
	Return *CancelOrderReturn `json:"return,omitempty"`
}

type CancelOrderReturn struct {
	OrderID       int64                  `json:"order_id"`
	ClientOrderID string                 `json:"client_order_id,omitempty"`
	Type          string                 `json:"type"`
	Pair          string                 `json:"pair"`
	Balance       map[string]interface{} `json:"balance"`
}

// Withdraw Fee response
type WithdrawFeeResponse struct {
	BaseResponse
	Return *WithdrawFeeReturn `json:"return,omitempty"`
}

type WithdrawFeeReturn struct {
	ServerTime  int64   `json:"server_time"`
	WithdrawFee float64 `json:"withdraw_fee"`
	Currency    string  `json:"currency"`
}

// Withdraw Coin response
type WithdrawCoinResponse struct {
	BaseResponse
	Status           string `json:"status,omitempty"`
	WithdrawCurrency string `json:"withdraw_currency,omitempty"`
	WithdrawAddress  string `json:"withdraw_address,omitempty"`
	WithdrawAmount   string `json:"withdraw_amount,omitempty"`
	Fee              string `json:"fee,omitempty"`
	AmountAfterFee   string `json:"amount_after_fee,omitempty"`
	SubmitTime       string `json:"submit_time,omitempty"`
	WithdrawID       string `json:"withdraw_id,omitempty"`
	TXID             string `json:"txid,omitempty"`
	WithdrawUsername string `json:"withdraw_username,omitempty"`
}

// List Downline response
type ListDownlineResponse struct {
	BaseResponse
	Return *ListDownlineReturn `json:"return,omitempty"`
}

type ListDownlineReturn struct {
	CurrPage         int              `json:"curr_page"`
	TotalPage        int              `json:"total_page"`
	TotalDataPerPage int              `json:"total_data_per_page"`
	Total            int              `json:"total"`
	Data             []DownlineRecord `json:"data"`
}

type DownlineRecord struct {
	Name             string `json:"name"`
	Username         string `json:"username"`
	RegistrationDate string `json:"registration_date"`
	EmailVerified    bool   `json:"email_verified"`
	IDVerified       bool   `json:"id_verified"`
	Level            string `json:"level"`
	End              string `json:"end"`
	Start            string `json:"start"`
}

// Check Downline response
type CheckDownlineResponse struct {
	BaseResponse
	IsDownline string `json:"is_downline,omitempty"`
}

// Create Voucher response
type CreateVoucherResponse struct {
	BaseResponse
	WithdrawID int64  `json:"withdraw_id,omitempty"`
	RP         int64  `json:"rp,omitempty"`
	SubmitTime string `json:"submit_time,omitempty"`
	Voucher    string `json:"voucher,omitempty"`
}

// Rate limit error response
type RateLimitResponse struct {
	BaseResponse
	Message string `json:"message,omitempty"`
}

// Helper methods for handling different response formats

// UnmarshalOpenOrders handles the dynamic nature of open orders response
func (r *OpenOrdersResponse) UnmarshalOpenOrders() ([]Order, map[string][]Order, error) {
	if r.Return == nil {
		return nil, nil, nil
	}

	// Try to unmarshal as array first (when pair is specified)
	var withPair OpenOrdersWithPair
	if err := json.Unmarshal([]byte(r.Return.Orders.(string)), &withPair); err == nil {
		return withPair.Orders, nil, nil
	}

	// Try to unmarshal as map (when pair is not specified)
	var withoutPair OpenOrdersWithoutPair
	if err := json.Unmarshal([]byte(r.Return.Orders.(string)), &withoutPair); err == nil {
		return nil, withoutPair.Orders, nil
	}

	return nil, nil, fmt.Errorf("unable to unmarshal orders")
}

// Callback structures for withdraw operations
type WithdrawCallback struct {
	RequestID        string `json:"request_id"`
	WithdrawCurrency string `json:"withdraw_currency"`
	WithdrawAddress  string `json:"withdraw_address"`
	WithdrawAmount   string `json:"withdraw_amount"`
	WithdrawMemo     string `json:"withdraw_memo,omitempty"`
	WithdrawUsername string `json:"withdraw_username,omitempty"`
	RequesterIP      string `json:"requester_ip"`
	RequestDate      string `json:"request_date"`
}
