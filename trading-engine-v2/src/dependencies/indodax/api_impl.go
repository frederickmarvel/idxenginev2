package indodax

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/dependencies/indodax/response"
)

type Client struct {
	baseURL   string
	apiKey    string
	secretKey string
	client    *http.Client
}

// NewClient creates a new Indodax API client
func NewClient(apiKey, secretKey string) *Client {
	return &Client{
		baseURL:   "https://indodax.com/tapi",
		apiKey:    apiKey,
		secretKey: secretKey,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// generateSignature creates HMAC-SHA512 signature for the request
func (c *Client) generateSignature(params url.Values) string {
	h := hmac.New(sha512.New, []byte(c.secretKey))
	h.Write([]byte(params.Encode()))
	return hex.EncodeToString(h.Sum(nil))
}

// request makes authenticated request to Indodax API
func (c *Client) request(method string, params map[string]string) ([]byte, error) {
	data := url.Values{}
	data.Set("method", method)
	data.Set("timestamp", strconv.FormatInt(time.Now().UnixMilli(), 10))

	// Add additional parameters
	for key, value := range params {
		if value != "" {
			data.Set(key, value)
		}
	}

	signature := c.generateSignature(data)

	req, err := http.NewRequest("POST", c.baseURL, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Key", c.apiKey)
	req.Header.Set("Sign", signature)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result bytes.Buffer
	_, err = result.ReadFrom(resp.Body)
	if err != nil {
		return nil, err
	}

	return result.Bytes(), nil
}

// GetInfo retrieves account information
func (c *Client) GetInfo() (*response.GetInfoResponse, error) {
	data, err := c.request("getInfo", nil)
	if err != nil {
		return nil, err
	}

	var resp response.GetInfoResponse
	err = json.Unmarshal(data, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetTransactionHistory retrieves transaction history
func (c *Client) GetTransactionHistory(start, end string) (*response.TransHistoryResponse, error) {
	params := make(map[string]string)
	if start != "" {
		params["start"] = start
	}
	if end != "" {
		params["end"] = end
	}

	data, err := c.request("transHistory", params)
	if err != nil {
		return nil, err
	}

	var resp response.TransHistoryResponse
	err = json.Unmarshal(data, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetDepositHistory retrieves deposit history with optional filtering
func (c *Client) GetDepositHistory(start, end, pair string) (*DepositHistoryResponse, error) {
	transResp, err := c.GetTransactionHistory(start, end)
	if err != nil {
		return nil, err
	}

	if transResp.Success != 1 || transResp.Return == nil || transResp.Return.Deposit == nil {
		return &DepositHistoryResponse{
			Success: false,
			Data:    nil,
		}, nil
	}

	originalDeposits := transResp.Return.Deposit
	nonEmptyDeposits := make(map[string]interface{})

	// Normalize keys to lowercase and filter non-empty deposits
	for currency, transactions := range originalDeposits {
		if len(transactions) > 0 {
			nonEmptyDeposits[currency] = transactions
		}
	}

	// If pair is specified, filter by pair
	if pair != "" {
		pairKey := pair
		if deposits, exists := nonEmptyDeposits[pairKey]; exists {
			filteredTransactions := deposits.([]response.TransactionRecord)

			// Filter by date range if provided
			if start != "" && end != "" {
				startTime, err1 := time.Parse(time.RFC3339, start)
				endTime, err2 := time.Parse(time.RFC3339, end)

				if err1 == nil && err2 == nil {
					var filtered []response.TransactionRecord
					for _, tx := range filteredTransactions {
						txTime, err := strconv.ParseInt(tx.SuccessTime, 10, 64)
						if err == nil {
							txTimeMs := txTime * 1000
							if txTimeMs >= startTime.UnixMilli() && txTimeMs <= endTime.UnixMilli() {
								filtered = append(filtered, tx)
							}
						}
					}
					filteredTransactions = filtered
				}
			}

			return &DepositHistoryResponse{
				Success: true,
				Data: map[string]map[string]interface{}{
					"deposit": {
						pairKey: filteredTransactions,
					},
				},
			}, nil
		}
	}

	return &DepositHistoryResponse{
		Success: true,
		Data: map[string]map[string]interface{}{
			"deposit": nonEmptyDeposits,
		},
	}, nil
}

// GetWithdrawalHistory retrieves withdrawal history with optional filtering
func (c *Client) GetWithdrawalHistory(start, end, pair string) (*WithdrawalHistoryResponse, error) {
	transResp, err := c.GetTransactionHistory(start, end)
	if err != nil {
		return nil, err
	}

	if transResp.Success != 1 || transResp.Return == nil || transResp.Return.Withdraw == nil {
		return &WithdrawalHistoryResponse{
			Success: false,
			Message: "Failed to fetch withdraw history",
			Debug: map[string]interface{}{
				"responseSuccess": transResp.Success,
				"hasReturn":       transResp.Return != nil,
				"hasWithdraw":     transResp.Return != nil && transResp.Return.Withdraw != nil,
			},
		}, nil
	}

	originalWithdrawals := transResp.Return.Withdraw
	nonEmptyWithdrawals := make(map[string]interface{})

	// Normalize keys to lowercase and filter non-empty withdrawals
	for currency, transactions := range originalWithdrawals {
		if len(transactions) > 0 {
			nonEmptyWithdrawals[currency] = transactions
		}
	}

	// If pair is specified, filter by pair
	if pair != "" {
		pairKey := pair
		if withdrawals, exists := nonEmptyWithdrawals[pairKey]; exists {
			filteredTransactions := withdrawals.([]response.TransactionRecord)

			// Filter by date range if provided
			if start != "" && end != "" {
				startTime, err1 := time.Parse(time.RFC3339, start)
				endTime, err2 := time.Parse(time.RFC3339, end)

				if err1 == nil && err2 == nil {
					var filtered []response.TransactionRecord
					for _, tx := range filteredTransactions {
						txTime, err := strconv.ParseInt(tx.SuccessTime, 10, 64)
						if err == nil {
							txTimeMs := txTime * 1000
							if txTimeMs >= startTime.UnixMilli() && txTimeMs <= endTime.UnixMilli() {
								filtered = append(filtered, tx)
							}
						}
					}
					filteredTransactions = filtered
				}
			}

			return &WithdrawalHistoryResponse{
				Success: true,
				Data: map[string]map[string]interface{}{
					"withdraw": {
						pairKey: filteredTransactions,
					},
				},
			}, nil
		} else {
			return &WithdrawalHistoryResponse{
				Success: true,
				Data: map[string]map[string]interface{}{
					"withdraw": {
						pairKey: []interface{}{}, // Return empty array if not found
					},
				},
			}, nil
		}
	}

	return &WithdrawalHistoryResponse{
		Success: true,
		Data: map[string]map[string]interface{}{
			"withdraw": nonEmptyWithdrawals,
		},
	}, nil
}

// GetTradeHistory retrieves trade history
func (c *Client) GetTradeHistory(pair string, count, fromID, endID *int, order string, since, end *int64, orderID *int) (*response.TradeHistoryResponse, error) {
	params := map[string]string{
		"pair": pair,
	}

	if count != nil {
		params["count"] = strconv.Itoa(*count)
	}
	if fromID != nil {
		params["from_id"] = strconv.Itoa(*fromID)
	}
	if endID != nil {
		params["end_id"] = strconv.Itoa(*endID)
	}
	if order != "" {
		params["order"] = order
	}
	if since != nil {
		params["since"] = strconv.FormatInt(*since, 10)
	}
	if end != nil {
		params["end"] = strconv.FormatInt(*end, 10)
	}
	if orderID != nil {
		params["order_id"] = strconv.Itoa(*orderID)
	}

	data, err := c.request("tradeHistory", params)
	if err != nil {
		return nil, err
	}

	var resp response.TradeHistoryResponse
	err = json.Unmarshal(data, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetOpenOrders retrieves open orders
func (c *Client) GetOpenOrders(pair string) (*response.OpenOrdersResponse, error) {
	params := make(map[string]string)
	if pair != "" {
		params["pair"] = pair
	}

	data, err := c.request("openOrders", params)
	if err != nil {
		return nil, err
	}

	var resp response.OpenOrdersResponse
	err = json.Unmarshal(data, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetOrderHistory retrieves order history
func (c *Client) GetOrderHistory(pair string, count, fromID, endID *int, order string, since, end *int64, orderID *int) (*response.OrderHistoryResponse, error) {
	params := map[string]string{
		"pair": pair,
	}

	if count != nil {
		params["count"] = strconv.Itoa(*count)
	} else {
		params["count"] = "1000" // default
	}

	if fromID != nil {
		params["from_id"] = strconv.Itoa(*fromID)
	}
	if endID != nil {
		params["end_id"] = strconv.Itoa(*endID)
	}
	if order != "" {
		params["order"] = order
	} else {
		params["order"] = "desc" // default
	}
	if since != nil {
		params["since"] = strconv.FormatInt(*since, 10)
	}
	if end != nil {
		params["end"] = strconv.FormatInt(*end, 10)
	}
	if orderID != nil {
		params["order_id"] = strconv.Itoa(*orderID)
	}

	data, err := c.request("orderHistory", params)
	if err != nil {
		return nil, err
	}

	var resp response.OrderHistoryResponse
	err = json.Unmarshal(data, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetOrder retrieves specific order details
func (c *Client) GetOrder(pair string, orderID int) (*response.GetOrderResponse, error) {
	params := map[string]string{
		"pair":     pair,
		"order_id": strconv.Itoa(orderID),
	}

	data, err := c.request("getOrder", params)
	if err != nil {
		return nil, err
	}

	var resp response.GetOrderResponse
	err = json.Unmarshal(data, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetOrderByClientOrderID retrieves order by client order ID
func (c *Client) GetOrderByClientOrderID(clientOrderID string) (*response.GetOrderResponse, error) {
	params := map[string]string{
		"client_order_id": clientOrderID,
	}

	data, err := c.request("getOrderByClientOrderId", params)
	if err != nil {
		return nil, err
	}

	var resp response.GetOrderResponse
	err = json.Unmarshal(data, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// CancelOrder cancels an order
func (c *Client) CancelOrder(pair string, orderID int, orderType, tradeType string) (*response.CancelOrderResponse, error) {
	params := map[string]string{
		"pair":       pair,
		"order_id":   strconv.Itoa(orderID),
		"type":       tradeType,
		"order_type": orderType,
	}

	data, err := c.request("cancelOrder", params)
	if err != nil {
		return nil, err
	}

	var resp response.CancelOrderResponse
	err = json.Unmarshal(data, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// CancelOrderByClientOrderID cancels order by client order ID
func (c *Client) CancelOrderByClientOrderID(clientOrderID string) (*response.CancelOrderResponse, error) {
	params := map[string]string{
		"client_order_id": clientOrderID,
	}

	data, err := c.request("cancelByClientOrderId", params)
	if err != nil {
		return nil, err
	}

	var resp response.CancelOrderResponse
	err = json.Unmarshal(data, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// GetWithdrawFee retrieves withdrawal fee information
func (c *Client) GetWithdrawFee(currency, network string) (*response.WithdrawFeeResponse, error) {
	params := map[string]string{
		"currency": currency,
	}
	if network != "" {
		params["network"] = network
	}

	data, err := c.request("withdrawFee", params)
	if err != nil {
		return nil, err
	}

	var resp response.WithdrawFeeResponse
	err = json.Unmarshal(data, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// WithdrawCoin initiates a cryptocurrency withdrawal
func (c *Client) WithdrawCoin(currency, withdrawAddress string, withdrawAmount float64, requestID, network, withdrawMemo, withdrawInputMethod, withdrawUsername string) (*response.WithdrawCoinResponse, error) {
	params := map[string]string{
		"currency":         currency,
		"withdraw_address": withdrawAddress,
		"withdraw_amount":  fmt.Sprintf("%.8f", withdrawAmount),
		"request_id":       requestID,
	}

	if network != "" {
		params["network"] = network
	}
	if withdrawMemo != "" {
		params["withdraw_memo"] = withdrawMemo
	}
	if withdrawInputMethod != "" {
		params["withdraw_input_method"] = withdrawInputMethod
	}
	if withdrawUsername != "" {
		params["withdraw_username"] = withdrawUsername
	}

	data, err := c.request("withdrawCoin", params)
	if err != nil {
		return nil, err
	}

	var resp response.WithdrawCoinResponse
	err = json.Unmarshal(data, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// ListDownline lists downline users
func (c *Client) ListDownline(page, limit int) (*response.ListDownlineResponse, error) {
	params := map[string]string{
		"page":  strconv.Itoa(page),
		"limit": strconv.Itoa(limit),
	}

	data, err := c.request("listDownline", params)
	if err != nil {
		return nil, err
	}

	var resp response.ListDownlineResponse
	err = json.Unmarshal(data, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// CheckDownline checks if an email is a downline
func (c *Client) CheckDownline(email string) (*response.CheckDownlineResponse, error) {
	params := map[string]string{
		"email": email,
	}

	data, err := c.request("checkDownline", params)
	if err != nil {
		return nil, err
	}

	var resp response.CheckDownlineResponse
	err = json.Unmarshal(data, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}

// CreateVoucher creates a voucher
func (c *Client) CreateVoucher(amount float64, toEmail string) (*response.CreateVoucherResponse, error) {
	params := map[string]string{
		"amount":   fmt.Sprintf("%.0f", amount),
		"to_email": toEmail,
	}

	data, err := c.request("createVoucher", params)
	if err != nil {
		return nil, err
	}

	var resp response.CreateVoucherResponse
	err = json.Unmarshal(data, &resp)
	if err != nil {
		return nil, err
	}

	return &resp, nil
}
