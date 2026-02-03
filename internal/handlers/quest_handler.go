package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/tonbari/english-app-backend/internal/service"
)

type QuestHandler struct {
	QuestService *service.QuestService
}

func NewQuestHandler(QuestService *service.QuestService) *QuestHandler {
	return &QuestHandler{QuestService: QuestService}
}

func (q *QuestHandler) GetDailyQuests(c *gin.Context) {
	userID := c.GetUint("user_id")

	if err := q.QuestService.GenerateDailyQuests(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate Daily Quests"})
		return
	}

	quests, err := q.QuestService.GetUserQuests(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get Quests"})
		return
	}

	c.JSON(http.StatusOK, quests)
}

func (q *QuestHandler) ClaimQuestReward(c *gin.Context) {
	userID := c.GetUint("user_id")

	questIDStr := c.Param("id")
	questID, err := strconv.ParseUint(questIDStr, 10, 32)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Couldn't parse achievement id"})
		return
	}

	if err := q.QuestService.ClaimQuestReward(userID, uint(questID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to claim Quests"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "Quest reward claimed successfully"})
}
