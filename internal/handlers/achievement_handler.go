package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/tonbari/english-app-backend/internal/service"
)

type AchievementHandler struct {
	AchievementService *service.AchievementService
}

func NewAchievementHandler(
	AchievementService *service.AchievementService,
) *AchievementHandler {
	return &AchievementHandler{AchievementService: AchievementService}
}

func (h *AchievementHandler) GetUserAchievements(c *gin.Context) {
	userID := c.GetUint("user_id")

	achievements, err := h.AchievementService.GetUserAchievements(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Faield to get user's achievements"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"achievements": achievements})
}

func (h *AchievementHandler) ClaimAchievementReward(c *gin.Context) {
	userID := c.GetUint("user_id")

	achievementIDStr := c.Param("id")
	achievementID, err := strconv.ParseUint(achievementIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Couldn't parse achievement id"})
		return
	}

	if err := h.AchievementService.ClaimAchievementReward(userID, uint(achievementID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to claim reward"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Reward claimed successfully"})
}
