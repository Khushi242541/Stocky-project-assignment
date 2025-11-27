package services

import (
	"sync"
	"time"

	"stocky-project/internal/models"
)

var rewards []models.Reward
var mu sync.Mutex
var idCounter int64 = 1

// Create reward and store in memory
func AddReward(r models.Reward) models.Reward {
	mu.Lock()
	defer mu.Unlock()

	r.ID = idCounter
	idCounter++

	// if no timestamp sent, auto-generate
	if r.Timestamp == "" {
		r.Timestamp = time.Now().Format(time.RFC3339)
	}

	rewards = append(rewards, r)
	return r
}

// Fetch today's rewards for user
func GetTodayRewards(userId string) []models.Reward {
	mu.Lock()
	defer mu.Unlock()

	today := time.Now().Format("2006-01-02")
	var result []models.Reward

	for _, r := range rewards {
		if r.UserID == userId && r.Timestamp[:10] == today {
			result = append(result, r)
		}
	}
	return result
}

// Return all past rewards (NOT today)
func GetHistoricalRewards(userId string) []models.Reward {
	mu.Lock()
	defer mu.Unlock()

	today := time.Now().Format("2006-01-02")
	var result []models.Reward

	for _, r := range rewards {
		if r.UserID == userId && r.Timestamp[:10] != today {
			result = append(result, r)
		}
	}
	return result
}

// Calculate total shares for user (portfolio)
func GetPortfolioValue(userId string) float64 {
	mu.Lock()
	defer mu.Unlock()

	total := 0.0
	for _, r := range rewards {
		if r.UserID == userId {
			total += r.Shares
		}
	}
	return total
}
