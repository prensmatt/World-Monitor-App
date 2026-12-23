package model

import "time"

type ExchangeRate struct {
    ID           int64     `json:"id"`
    DomainID     int       `json:"domain_id"`
    SourceID     int       `json:"source_id"`
    Date         time.Time `json:"date"`
    BaseCurrency string    `json:"base_currency"`
    QuoteCurrency string   `json:"quote_currency"`
    Rate         float64   `json:"rate"`
    ContentHash  string    `json:"content_hash"`
    UpdatedAt    time.Time `json:"updated_at"`
}

type ExchangeRateInput struct {
    Date  time.Time `json:"Date"`
    Base  string    `json:"Base"`
    Quote string    `json:"Quote"`
    Rate  float64   `json:"Rate"`
}