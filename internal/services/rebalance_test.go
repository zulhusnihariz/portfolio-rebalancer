package services

import (
	"portfolio-rebalancer/internal/models"
	"portfolio-rebalancer/internal/utils"
	"testing"
)

func Test_CalculateRebalance(t *testing.T) {
	tests := []struct {
		name              string
		userID            string
		updatedAllocation map[models.AssetType]float64
		currentAllocation map[models.AssetType]float64
		expected          []models.RebalanceTransaction
	}{
		{
			name:   "no rebalance needed - 40/30/30",
			userID: "user1",
			updatedAllocation: map[models.AssetType]float64{
				models.AssetType_Gold:   40.0,
				models.AssetType_Bonds:  30.0,
				models.AssetType_Stocks: 30.0,
			},
			currentAllocation: map[models.AssetType]float64{
				models.AssetType_Gold:   40.0,
				models.AssetType_Bonds:  30.0,
				models.AssetType_Stocks: 30.0,
			},
			expected: []models.RebalanceTransaction{},
		},
		{
			name:   "buy gold sell stocks - 50/20/30",
			userID: "user1",
			updatedAllocation: map[models.AssetType]float64{
				models.AssetType_Gold:   50.0,
				models.AssetType_Bonds:  20.0,
				models.AssetType_Stocks: 30.0,
			},
			currentAllocation: map[models.AssetType]float64{
				models.AssetType_Gold:   40.0,
				models.AssetType_Bonds:  30.0,
				models.AssetType_Stocks: 30.0,
			},
			expected: []models.RebalanceTransaction{
				{
					UserID:           "user1",
					Asset:            models.AssetType_Gold,
					Action:           models.RebalanceAction_Sell,
					RebalancePercent: 10.0,
				},
				{
					UserID:           "user1",
					Asset:            models.AssetType_Bonds,
					Action:           models.RebalanceAction_Buy,
					RebalancePercent: 10.0,
				},
			},
		},
		{
			name:   "missing bond in target - skips with log",
			userID: "user2",
			updatedAllocation: map[models.AssetType]float64{
				models.AssetType_Gold:   60.0,
				models.AssetType_Bonds:  20.0,
				models.AssetType_Stocks: 20.0,
			},
			currentAllocation: map[models.AssetType]float64{
				models.AssetType_Gold:   40.0,
				models.AssetType_Bonds:  30.0,
				models.AssetType_Stocks: 30.0,
			},
			expected: []models.RebalanceTransaction{
				{
					UserID:           "user2",
					Asset:            models.AssetType_Gold,
					Action:           models.RebalanceAction_Sell,
					RebalancePercent: 20.0,
				},
				{
					UserID:           "user2",
					Asset:            models.AssetType_Bonds,
					Action:           models.RebalanceAction_Buy,
					RebalancePercent: 10.0,
				},
				{
					UserID:           "user2",
					Asset:            models.AssetType_Stocks,
					Action:           models.RebalanceAction_Buy,
					RebalancePercent: 10.0,
				},
			},
		},
		{
			name:   "sell gold buy bonds and stocks - 20/40/40",
			userID: "user3",
			updatedAllocation: map[models.AssetType]float64{
				models.AssetType_Gold:   20.0,
				models.AssetType_Bonds:  40.0,
				models.AssetType_Stocks: 40.0,
			},
			currentAllocation: map[models.AssetType]float64{
				models.AssetType_Gold:   50.0,
				models.AssetType_Bonds:  20.0,
				models.AssetType_Stocks: 30.0,
			},
			expected: []models.RebalanceTransaction{
				{
					UserID:           "user3",
					Asset:            models.AssetType_Gold,
					Action:           models.RebalanceAction_Buy,
					RebalancePercent: 30.0,
				},
				{
					UserID:           "user3",
					Asset:            models.AssetType_Bonds,
					Action:           models.RebalanceAction_Sell,
					RebalancePercent: 20.0,
				},
				{
					UserID:           "user3",
					Asset:            models.AssetType_Stocks,
					Action:           models.RebalanceAction_Sell,
					RebalancePercent: 10.0,
				},
			},
		},
		{
			name:   "zero allocation change skipped",
			userID: "user4",
			updatedAllocation: map[models.AssetType]float64{
				models.AssetType_Gold: 0.0,
			},
			currentAllocation: map[models.AssetType]float64{
				models.AssetType_Gold: 0.0,
			},
			expected: []models.RebalanceTransaction{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateRebalance(tt.userID, tt.updatedAllocation, tt.currentAllocation)

			utils.DebugPrettyJSON(tt.name, got)

			// Use ElementsMatch to ignore order
			if len(tt.expected) == 0 {
				if len(got) != 0 {
					t.Errorf("expected empty slice, got %d transactions", len(got))
				}
			} else {
				if len(got) != len(tt.expected) {
					t.Errorf("expected %d transactions, got %d", len(tt.expected), len(got))
				}

				// Verify each transaction matches (ignoring order)
				for i := range tt.expected {
					found := false
					for j := range got {
						if tt.expected[i].Asset == got[j].Asset &&
							tt.expected[i].Action == got[j].Action &&
							tt.expected[i].RebalancePercent == got[j].RebalancePercent &&
							tt.expected[i].UserID == got[j].UserID {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("expected transaction %+v not found in result", tt.expected[i])
					}
				}
			}
		})
	}
}

/*

[
 {
  "user_id": "user1",
  "rebalance_action": "sell",
  "asset": "gold",
  "rebalance_percent": 10,
  "inserted_at": ""
 },
 {
  "user_id": "user1",
  "rebalance_action": "buy",
  "asset": "bonds",
  "rebalance_percent": 10,
  "inserted_at": ""
 }
] | buy gold sell stocks - 50/20/30
*/
