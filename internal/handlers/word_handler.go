package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/tonbari/english-app-backend/internal/service"
	"github.com/tonbari/english-app-backend/pgk/srs"
)

type WordHandler struct {
	wordService *service.WordService
}

func NewWordHandler(wordService *service.WordService) *WordHandler {
	return &WordHandler{wordService: wordService}
}

func (h *WordHandler) GetStudyPlan(c *gin.Context) {
	userID := c.GetUint("user_id")

	studyPlan, err := h.wordService.GetStudyPlan(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get study plan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"study_plan": studyPlan})
}

func (h *WordHandler) MarkWordAsLearned(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req struct {
		WordID uint `json:"word_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	if err := h.wordService.MarkWordAsLearned(userID, req.WordID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark word as learned"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Word marked as learned"})
}

func (h *WordHandler) ProcessReview(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req struct {
		WordID       uint              `json:"word_id" binding:"required"`
		Quality      srs.AnswerQuality `json:"quality" binding:"required"`
		ResponseTime int               `json:"response_time"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	if err := h.wordService.ProcessWordReview(userID, req.WordID, req.Quality, req.ResponseTime); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process review"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Review processed"})
}

func (h *WordHandler) GetQuizWords(c *gin.Context) {
	userID := c.GetUint("user_id")

	countStr := c.DefaultQuery("count", "10")
	count, err := strconv.Atoi(countStr)
	if err != nil || count <= 0 {
		count = 10
	}

	words, err := h.wordService.GetWordsForQuiz(userID, count)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get words"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"words": words})
}
