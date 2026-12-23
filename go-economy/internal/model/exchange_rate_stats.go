package model

type ExchangeRateStats struct {
	TotalRecords    int `json:"total_records"`
	BaseCurrencies  int `json:"base_currencies"`
	QuoteCurrencies int `json:"quote_currencies"`
}