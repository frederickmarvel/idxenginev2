package service

import (
	"fmt"
	"strings"
)

type TrendFetchParams struct {
	Tickers []string `json:"tickers" validate:"required,min=1"`
}

func (p TrendFetchParams) IsMandatoryFilled() bool {
	return len(p.Tickers) > 0
}

func (p TrendFetchParams) MandatorySchema() string {
	return fmt.Sprintf("{ tickers: [ %s ] }", strings.Join(p.Tickers, ", "))
}

func (p TrendFetchParams) MandatoryErrors() []ParamError {
	var errors []ParamError
	if len(p.Tickers) == 0 {
		errors = append(errors, ParamError{
			Field:   "tickers",
			Message: "tickers must not be empty",
		})
	}
	return errors
}

type TickerData struct {
	Symbol string   `json:"symbol"`
	Prices []string `json:"prices"`
}
