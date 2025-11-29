package services

import (
	"log/slog"
	"math"
	"portfolio-rebalancer/internal/models"
)

func CalculateRebalance(userID string, updatedAllocation, currentAllocation map[models.AssetType]float64) []models.RebalanceTransaction {
	var rebalanceTransactions = []models.RebalanceTransaction{}
	for assetType, currentAllocation := range currentAllocation {
		newAllocation, exists := updatedAllocation[assetType]
		if !exists {
			slog.Error("asset does not exists in new allocation",
				slog.String("user_id", userID),
				slog.String("asset", string(assetType)),
			)

			continue
		}

		percentDifference := newAllocation - currentAllocation
		if percentDifference == 0 {
			slog.Info("portfolio rebalance not needed",
				slog.String("user_id", userID),
				slog.String("asset", string(assetType)),
			)
			continue
		}

		rebalanceTransaction := models.RebalanceTransaction{
			UserID: userID,
			Asset:  assetType,
		}

		if percentDifference > 0 {
			rebalanceTransaction.Action = models.RebalanceAction_Sell
		} else {
			rebalanceTransaction.Action = models.RebalanceAction_Buy
		}

		rebalanceTransaction.RebalancePercent = math.Abs(percentDifference)
		rebalanceTransactions = append(rebalanceTransactions, rebalanceTransaction)
	}

	return rebalanceTransactions
}
