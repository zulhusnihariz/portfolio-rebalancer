package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"portfolio-rebalancer/internal/models"
	"portfolio-rebalancer/internal/services"
	"portfolio-rebalancer/internal/storage"
	"time"
)

// HandlePortfolio handles new portfolio creation requests (feel free to update the request parameter/model)
// Sample Request (POST /portfolio):
//
//	{
//	    "user_id": "1",
//	    "allocation": {"stocks": 60, "bonds": 30, "gold": 10}
//	}
func HandlePortfolio(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var p models.Portfolio
	err := json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	if err := storage.SavePortfolio(ctx, p); err != nil {
		slog.Error("Unable to save portfolio",
			slog.Any("portfolio", p),
			slog.String("error", err.Error()),
		)

		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}

// HandleRebalance handles portfolio rebalance requests from 3rd party provider (feel free to update the request parameter/model)
// Sample Request (POST /rebalance):
//
//	{
//	    "user_id": "1",
//	    "new_allocation": {"stocks": 70, "bonds": 20, "gold": 10}
//	}
func HandleRebalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.UpdatedPortfolio
	json.NewDecoder(r.Body).Decode(&req)

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	userID := req.UserID

	originalPortfolio, err := storage.GetPortfolio(ctx, userID)
	if err != nil {
		slog.Error("Unable to get user's portfolio",
			slog.Any("req", req),
			slog.String("error", err.Error()),
		)

		http.Error(w, "Something went wrong", http.StatusBadRequest)
		return
	}

	rebalanceTransactions := services.CalculateRebalance(userID, req.NewAllocation, originalPortfolio.Allocation)

	if err := storage.SaveRebalanceTransactions(ctx, rebalanceTransactions); err != nil {
		slog.Error("Unable to save rebalance transactions",
			slog.Any("req", req),
			slog.String("error", err.Error()),
		)

		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
