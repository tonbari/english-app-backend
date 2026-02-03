package srs

import (
	"time"

	"github.com/tonbari/english-app-backend/internal/models"
)

type StudySession struct {
	UserID       uint
	StartedAt    time.Time
	EndedAt      time.Time
	WordsStudied []WordsStudyResult
}

type WordsStudyResult struct {
	WordID       uint
	Quality      AnswerQuality
	ResponseTime int
	ContextUsed  bool
}

type StudyPlan struct {
	DueWords []models.LearnedWord
	NewWords []models.Word
}

func GenerateStudyPlan(learnedWords []models.LearnedWord, words []models.Word) *StudyPlan {
	var dueWords []models.LearnedWord
	now := time.Now()
	for _, lw := range learnedWords {
		if lw.NextReviewDate.Before(now) || lw.NextReviewDate.Equal(now) {
			dueWords = append(dueWords, lw)
		}
	}

	return &StudyPlan{
		DueWords: dueWords,
		NewWords: words,
	}
}
