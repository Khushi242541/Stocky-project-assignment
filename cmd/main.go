package main

import (
	"stocky-project/internal/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.POST("/reward", handlers.CreateReward)
	r.GET("/today-stocks/:userId", handlers.GetTodayRewards)
	r.GET("/historical-inr/:userId", handlers.GetHistoricalINR)
	r.GET("/stats/:userId", handlers.GetStats)
	r.GET("/portfolio/:userId", handlers.GetPortfolio)

	r.Run(":8080")
}
