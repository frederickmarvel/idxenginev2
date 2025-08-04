package entity

import "time"

type TWAPRequest struct {
	RequestID string
	Pair      string
	AmountIDR float64
	Timestamp time.Time
	Status    string
}
