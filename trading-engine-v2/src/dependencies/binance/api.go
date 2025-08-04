package binance

import (
	"gitlab.com/dana-kripto-indonesia/trading-engine-v2/src/dependencies/binance/response"
)

type binanceClient interface {
	FetchKlines(symbol string) ([]response.Kline, error)
}
