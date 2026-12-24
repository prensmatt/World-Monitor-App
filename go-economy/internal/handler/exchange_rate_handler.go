package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"go-economy/internal/model"
)

type ExchangeRateProcessor interface {
	ProcessRates(ctx context.Context, inputs []model.ExchangeRateInput) error
}

type ExchangeRateReader interface {
	GetLatestRates(ctx context.Context, baseCurrency string) ([]model.ExchangeRate, error)
	GetAllRates(ctx context.Context, baseCurrency string) ([]model.ExchangeRate, error)
	GetArchivedRates(
		ctx context.Context,
		baseCurrency string,
		quoteCurrency string,
		fromDate string,
		toDate string,
		page int,
		limit int,
	) ([]model.ExchangeRate, int, error)

}

type ExchangeRateHandler struct {
	service ExchangeRateProcessor
	reader  ExchangeRateReader
}

func NewExchangeRateHandler(s ExchangeRateProcessor, r ExchangeRateReader) *ExchangeRateHandler {
	return &ExchangeRateHandler{
		service: s,
		reader:  r,
	}
}

func (h *ExchangeRateHandler) CreateExchangeRates(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	defer r.Body.Close()

	var inputs []model.ExchangeRateInput

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&inputs); err != nil {
		http.Error(w, "invalid JSON payload", http.StatusBadRequest)
		return
	}

	if len(inputs) == 0 {
		http.Error(w, "exchange rate list cannot be empty", http.StatusBadRequest)
		return
	}

	err := h.service.ProcessRates(r.Context(), inputs)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	response := map[string]string{
		"message": "exchange rates saved successfully",
	}

	json.NewEncoder(w).Encode(response)
}

func (h *ExchangeRateHandler) GetLatestExchangeRates(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	baseCurrency := r.URL.Query().Get("base")
	if baseCurrency == "" {
		baseCurrency = "USD"
	}

	rates, err := h.reader.GetLatestRates(r.Context(), baseCurrency)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(rates); err != nil {
		return
	}
}

func (h *ExchangeRateHandler) GetAllExchangeRates(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	baseCurrency := r.URL.Query().Get("base")
	if baseCurrency == "" {
		baseCurrency = "USD"
	}

	rates, err := h.reader.GetAllRates(r.Context(), baseCurrency)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(rates); err != nil {
		return
	}
}


func (h *ExchangeRateHandler) GetArchivedExchangeRates(
	w http.ResponseWriter,
	r *http.Request,
) {
	query := r.URL.Query()

	baseCurrency := query.Get("base")
	quoteCurrency := query.Get("quote")
	fromDate := query.Get("from")
	toDate := query.Get("to")

	page := 1
	limit := 50

	if value := query.Get("page"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			http.Error(w, "invalid page", http.StatusBadRequest)
			return
		}
		page = parsed
	}

	if value := query.Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}
		limit = parsed
	}

	rates, totalRecords, err := h.reader.GetArchivedRates(
		r.Context(),
		baseCurrency,
		quoteCurrency,
		fromDate,
		toDate,
		page,
		limit,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	totalPages := 0
	if totalRecords > 0 {
		totalPages = (totalRecords + limit - 1) / limit
	}

	response := map[string]any{
		"data":          rates,
		"page":          page,
		"limit":         limit,
		"total_records": totalRecords,
		"total_pages":   totalPages,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}