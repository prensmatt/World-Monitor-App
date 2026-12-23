package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"go-economy/internal/model"
)

type ExchangeRateProcessor interface {
	ProcessRates(ctx context.Context, inputs []model.ExchangeRateInput) error
}

type ExchangeRateHandler struct {
	service ExchangeRateProcessor
}

func NewExchangeRateHandler(s ExchangeRateProcessor) *ExchangeRateHandler {
	return &ExchangeRateHandler{
		service: s,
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
