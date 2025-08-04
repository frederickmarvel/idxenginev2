package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/dependencies/indodax"
)

type IndodaxServiceImpl struct {
	indodaxClient indodax.IndodaxClient
}

func NewIndodaxService(indodaxClient indodax.IndodaxClient) IndodaxService {
	return &IndodaxServiceImpl{
		indodaxClient: indodaxClient,
	}
}

func (s *IndodaxServiceImpl) CombinedHistory(ctx context.Context, pair string, startDate, endDate *string) (*CombinedHistoryResponse, error, []error) {
	var fErrs []error

	// Convert date strings to unix timestamps if provided
	var sinceUnix, endUnix *int64
	if startDate != nil && *startDate != "" {
		if startTime, err := time.Parse(time.RFC3339, *startDate); err == nil {
			timestamp := startTime.Unix()
			sinceUnix = &timestamp
		} else {
			fErrs = append(fErrs, fmt.Errorf("invalid start date format: %s", *startDate))
		}
	}

	if endDate != nil && *endDate != "" {
		if endTime, err := time.Parse(time.RFC3339, *endDate); err == nil {
			timestamp := endTime.Unix()
			endUnix = &timestamp
		} else {
			fErrs = append(fErrs, fmt.Errorf("invalid end date format: %s", *endDate))
		}
	}

	// Get order history
	count := 1000
	order := "desc"
	orderHistory, err := s.indodaxClient.GetOrderHistory(pair, &count, nil, nil, order, sinceUnix, endUnix, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch order history: %w", err), fErrs
	}

	if orderHistory.Success != 1 || orderHistory.Return == nil || len(orderHistory.Return.Orders) == 0 {
		return &CombinedHistoryResponse{
			Success: true,
			Data: &CombinedHistoryData{
				Pair:    pair,
				Results: []CombinedResult{},
			},
		}, nil, fErrs
	}

	var combinedResults []CombinedResult

	// Process each order
	for _, order := range orderHistory.Return.Orders {
		// Convert order ID to int for trade history query
		orderIDInt, err := strconv.Atoi(order.OrderID)
		if err != nil {
			fErrs = append(fErrs, fmt.Errorf("invalid order ID: %s", order.OrderID))
			continue
		}

		// Get trade history for this specific order
		tradeHistory, err := s.indodaxClient.GetTradeHistory(pair, &count, nil, nil, "desc", nil, nil, &orderIDInt)
		if err != nil {
			fErrs = append(fErrs, fmt.Errorf("failed to fetch trade history for order %s: %w", order.OrderID, err))
			continue
		}

		if tradeHistory.Success != 1 || tradeHistory.Return == nil || len(tradeHistory.Return.Trades) == 0 {
			continue
		}

		trades := tradeHistory.Return.Trades

		var totalAmount, totalFee, totalPrice float64
		var tradeIDs []string

		// Process each trade
		for _, trade := range trades {
			// Get the currency amount for this pair
			currencyAmountStr, err := trade.GetCurrencyAmount(pair)
			if err != nil {
				fErrs = append(fErrs, fmt.Errorf("failed to get currency amount for trade %s: %w", trade.TradeID, err))
				continue
			}

			amount, err := strconv.ParseFloat(currencyAmountStr, 64)
			if err != nil {
				fErrs = append(fErrs, fmt.Errorf("invalid amount in trade %s: %s", trade.TradeID, currencyAmountStr))
				continue
			}

			price, err := strconv.ParseFloat(trade.Price, 64)
			if err != nil {
				fErrs = append(fErrs, fmt.Errorf("invalid price in trade %s: %s", trade.TradeID, trade.Price))
				continue
			}

			fee, err := strconv.ParseFloat(trade.Fee, 64)
			if err != nil {
				fErrs = append(fErrs, fmt.Errorf("invalid fee in trade %s: %s", trade.TradeID, trade.Fee))
				continue
			}

			totalAmount += amount
			totalFee += fee
			totalPrice += amount * price
			tradeIDs = append(tradeIDs, trade.TradeID)
		}

		// Calculate average price
		var averagePrice float64
		if totalAmount > 0 {
			averagePrice = totalPrice / totalAmount
		}

		// Convert finish_time to ISO string
		finishTime, err := strconv.ParseInt(order.FinishTime, 10, 64)
		if err != nil {
			fErrs = append(fErrs, fmt.Errorf("invalid finish time for order %s: %s", order.OrderID, order.FinishTime))
			continue
		}

		transactionDateTime := time.Unix(finishTime, 0).UTC().Format(time.RFC3339)

		// Create combined result
		combinedResult := CombinedResult{
			OrderID:             order.OrderID,
			Type:                order.Type,
			TotalAmount:         fmt.Sprintf("%.8f", totalAmount),
			TotalFee:            fmt.Sprintf("%.8f", totalFee),
			AveragePrice:        fmt.Sprintf("%.2f", averagePrice),
			TransactionDateTime: transactionDateTime,
			TradeIDs:            strings.Join(tradeIDs, ", "),
			Status:              order.Status,
		}

		combinedResults = append(combinedResults, combinedResult)
	}

	return &CombinedHistoryResponse{
		Success: true,
		Data: &CombinedHistoryData{
			Pair:    pair,
			Results: combinedResults,
		},
	}, nil, fErrs
}
