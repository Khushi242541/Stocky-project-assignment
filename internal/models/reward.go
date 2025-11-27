package models

type Reward struct {
	ID        int64   `json:"id"`
	UserID    string  `json:"userId"`
	Stock     string  `json:"stock"`
	Shares    float64 `json:"shares"`
	Timestamp string  `json:"timestamp"`
}
