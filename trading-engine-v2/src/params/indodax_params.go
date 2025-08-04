package params

// CombinedHistoryParams represents the parameters for fetching combined history
type CombinedHistoryParams struct {
	Pair      string  `json:"pair"`
	StartDate *string `json:"startDate,omitempty"`
	EndDate   *string `json:"endDate,omitempty"`
}
