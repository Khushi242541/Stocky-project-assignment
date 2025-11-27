package handlers

import (
	"net/http"
	"stocky-project/internal/models"
	"stocky-project/internal/services"

	"github.com/gin-gonic/gin"
)

func CreateReward(c *gin.Context) {
	var req models.Reward
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	created := services.AddReward(req)
	c.JSON(http.StatusOK, created)
}

func GetTodayRewards(c *gin.Context) {
	userId := c.Param("userId")
	result := services.GetTodayRewards(userId)
	c.JSON(http.StatusOK, result)
}

func GetHistoricalINR(c *gin.Context) {
	userId := c.Param("userId")
	result := services.GetHistoricalRewards(userId)
	c.JSON(http.StatusOK, result)
}

func GetStats(c *gin.Context) {
	userId := c.Param("userId")
	totalShares, totalINR := services.GetStats(userId)
	c.JSON(http.StatusOK, gin.H{
		"userId":      userId,
		"totalShares": totalShares,
		"totalINR":    totalINR,
	})
}

func GetPortfolio(c *gin.Context) {
	userId := c.Param("userId")
	result := services.GetPortfolio(userId)
	c.JSON(http.StatusOK, gin.H{
		"userId":    userId,
		"portfolio": result,
	})
}
