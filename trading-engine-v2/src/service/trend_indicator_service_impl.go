package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/shopspring/decimal"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/helpers"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/model/entity"
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/repository"
)

// TrendIndicatorServiceImpl implements the TrendIndicatorService interface
type TrendIndicatorServiceImpl struct {
	repo repository.TrendIndicatorRepository
}

// NewTrendIndicatorService creates a new TrendIndicatorService instance
func NewTrendIndicatorService(repo repository.TrendIndicatorRepository) TrendIndicatorService {
	return &TrendIndicatorServiceImpl{
		repo: repo,
	}
}

// Constants for trend calculation
var (
	LAMBDAS = []float64{0.5, 0.757858283, 0.870550563, 0.933032992, 0.965936329, 0.982820599}
	NFS     = []float64{1.0000, 1.0000, 1.0000, 1.0000, 1.0020, 1.0462}
)

// BinanceKline represents a candlestick from Binance API
type BinanceKline struct {
	OpenTime            int64
	Open                string
	High                string
	Low                 string
	Close               string
	Volume              string
	CloseTime           int64
	QuoteAssetVolume    string
	NumberOfTrades      int
	TakerBuyBaseVolume  string
	TakerBuyQuoteVolume string
	Ignore              string
}

// Update fetches new market data and calculates trend indicators
func (s *TrendIndicatorServiceImpl) Update(ctx context.Context) (*entity.TrendIndicator, error, []ParamError) {
	defer helpers.LogAndRethrowPanic()

	tickers := map[string]string{
		"bitcoin":  "BTCUSDT",
		"ethereum": "ETHUSDT",
		"solana":   "SOLUSDT",
	}

	indicators := make(map[string]float64)

	for name, ticker := range tickers {
		data, err := s.getBinanceData(ticker)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch data for %s: %w", name, err), nil
		}

		indicator, err := s.calculateTrendIndicator(data)
		if err != nil {
			return nil, fmt.Errorf("failed to calculate trend indicator for %s: %w", name, err), nil
		}

		indicators[name] = indicator
	}

	// Create a new trend indicator entity
	trendIndicator := &entity.TrendIndicator{
		BitcoinTrend:  decimal.NewFromFloat(indicators["bitcoin"]),
		EthereumTrend: decimal.NewFromFloat(indicators["ethereum"]),
		SolanaTrend:   decimal.NewFromFloat(indicators["solana"]),
		Timestamp:     time.Now(),
	}

	// Save to database
	err := s.repo.Create(ctx, trendIndicator)
	if err != nil {
		return nil, fmt.Errorf("failed to save trend indicator: %w", err), nil
	}

	return trendIndicator, nil, nil
}

// GetLatest retrieves the most recent trend indicator
func (s *TrendIndicatorServiceImpl) GetLatest(ctx context.Context) (*entity.TrendIndicator, error, []ParamError) {
	defer helpers.LogAndRethrowPanic()

	trendIndicator, err := s.repo.GetLatest(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest trend indicator: %w", err), nil
	}

	if trendIndicator == nil {
		return nil, fmt.Errorf("no trend indicator data available"), nil
	}

	return trendIndicator, nil, nil
}

// getBinanceData fetches historical price data from Binance API
func (s *TrendIndicatorServiceImpl) getBinanceData(ticker string) ([]BinanceKline, error) {
	url := fmt.Sprintf("https://api.binance.com/api/v3/klines?symbol=%s&interval=1d&limit=180", ticker)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var data [][]interface{}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	err = json.Unmarshal(body, &data)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	var klines []BinanceKline
	for _, item := range data {
		kline := BinanceKline{
			OpenTime:            int64(item[0].(float64)),
			Open:                item[1].(string),
			High:                item[2].(string),
			Low:                 item[3].(string),
			Close:               item[4].(string),
			Volume:              item[5].(string),
			CloseTime:           int64(item[6].(float64)),
			QuoteAssetVolume:    item[7].(string),
			NumberOfTrades:      int(item[8].(float64)),
			TakerBuyBaseVolume:  item[9].(string),
			TakerBuyQuoteVolume: item[10].(string),
			Ignore:              item[11].(string),
		}
		klines = append(klines, kline)
	}

	return klines, nil
}

// calculateEWMA calculates the exponentially weighted moving average
func (s *TrendIndicatorServiceImpl) calculateEWMA(data []BinanceKline, lam float64, nf float64) (float64, error) {
	if len(data) < 180 {
		return 0, fmt.Errorf("not enough data for 180-day window")
	}

	// Convert close prices to float64
	var closePrices []float64
	for i := len(data) - 1; i >= 0; i-- {
		closePrice, err := decimal.NewFromString(data[i].Close)
		if err != nil {
			return 0, fmt.Errorf("failed to parse close price: %w", err)
		}
		closePrices = append(closePrices, closePrice.InexactFloat64())
	}

	// Calculate weights
	weights := make([]float64, 180)
	for i := 0; i < 180; i++ {
		weights[i] = (1 - lam) * (lam) * float64(i)
	}

	// Calculate normalization factor and weighted sum
	var weightSum float64
	for _, w := range weights {
		weightSum += w
	}
	normalizationFactor := 1.0 / weightSum

	var weightedSum float64
	for i := 0; i < len(weights); i++ {
		weightedSum += weights[i] * closePrices[i] * nf
	}

	return normalizationFactor * weightedSum, nil
}

// calculateTrendIndicator calculates the trend indicator based on moving averages
func (s *TrendIndicatorServiceImpl) calculateTrendIndicator(data []BinanceKline) (float64, error) {
	if len(data) < 180 {
		return 0, fmt.Errorf("not enough data for trend calculation, need at least 180 days")
	}

	ma1, err := s.calculateEWMA(data, LAMBDAS[0], NFS[0]) // 1-day EWMA
	if err != nil {
		return 0, err
	}

	ma2_5, err := s.calculateEWMA(data, LAMBDAS[1], NFS[1]) // 2.5-day EWMA
	if err != nil {
		return 0, err
	}

	ma5, err := s.calculateEWMA(data, LAMBDAS[2], NFS[2]) // 5-day EWMA
	if err != nil {
		return 0, err
	}

	ma10, err := s.calculateEWMA(data, LAMBDAS[3], NFS[3]) // 10-day EWMA
	if err != nil {
		return 0, err
	}

	ma20, err := s.calculateEWMA(data, LAMBDAS[4], NFS[4]) // 20-day EWMA
	if err != nil {
		return 0, err
	}

	ma40, err := s.calculateEWMA(data, LAMBDAS[5], NFS[5]) // 40-day EWMA
	if err != nil {
		return 0, err
	}

	indicators := []float64{
		ma1 - ma5,
		ma2_5 - ma10,
		ma5 - ma20,
		ma10 - ma40,
	}

	var sum float64
	for _, ind := range indicators {
		if ind >= 0 {
			sum += 1
		} else {
			sum -= 1
		}
	}

	return sum / 4.0, nil
}
