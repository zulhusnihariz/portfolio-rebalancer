package models

type Portfolio struct {
	UserID     string                `json:"user_id"`
	Allocation map[AssetType]float64 `json:"allocation"` // Current user allocation in percentage terms
}

type UpdatedPortfolio struct {
	UserID        string                `json:"user_id"`
	NewAllocation map[AssetType]float64 `json:"new_allocation"` // Updated user allocation from provider in percentage terms
}

type RebalanceAction string

const (
	RebalanceAction_Buy  RebalanceAction = "buy"
	RebalanceAction_Sell RebalanceAction = "sell"
)

type AssetType string

const (
	AssetType_Stocks AssetType = "stocks"
	AssetType_Bonds  AssetType = "bonds"
	AssetType_Gold   AssetType = "gold"
)

type RebalanceTransaction struct {
	UserID           string          `json:"user_id"`
	Action           RebalanceAction `json:"rebalance_action"`
	Asset            AssetType       `json:"asset"`
	RebalancePercent float64         `json:"rebalance_percent"`
	InsertedAt       string          `json:"inserted_at"`
}
