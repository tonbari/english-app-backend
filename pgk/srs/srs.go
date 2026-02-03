package srs

import (
	"math"
	"time"

	"github.com/tonbari/english-app-backend/internal/models"
)

type AnswerQuality int

const (
	QualityBlackout AnswerQuality = iota
	QualityIncorrectRemembered
	QualityIncorrectFamiliar
	QualityCorrectDifficult
	QualityCorrectHesitation
	QualityPerfect
)

type SpacedRepetitionEngine struct {
	initialInterval int
	easyBonus       float64
	hardPenalty     float64
	minInterval     int
	maxInterval     int
}

func NewSpacedRepetitionEngine() *SpacedRepetitionEngine {
	return &SpacedRepetitionEngine{
		initialInterval: 1,
		easyBonus:       1.3,
		hardPenalty:     0.8,
		minInterval:     1,
		maxInterval:     356,
	}
}

func (srs *SpacedRepetitionEngine) ProcessReview(
	learnedWord *models.LearnedWord,
	quality AnswerQuality,
	contextUsed bool,
	responseTimeMs int,
) {
	learnedWord.TimesReviewed++

	if quality >= QualityCorrectDifficult {
		learnedWord.CorrectAnswers++
	}

	newInterval := srs.CalculateNextInterval(learnedWord, quality, responseTimeMs, contextUsed)

	learnedWord.MasteryLevel = srs.CalculateMasteryLevel(learnedWord, quality)

	learnedWord.NextReviewDate = time.Now().AddDate(0, 0, newInterval)
	learnedWord.LastReviewDate = time.Now()
}

func (srs *SpacedRepetitionEngine) CalculateNextInterval(learnedWord *models.LearnedWord, quality AnswerQuality, responseTimeMs int, contextUsed bool) int {
	//сброс прогресса при неправильном ответе
	if quality < QualityCorrectDifficult {
		return srs.handleIncorrectAnswer(learnedWord)
	}

	//алгоритм supermemo-2
	return srs.handleCorrectAnswer(learnedWord, quality, responseTimeMs, contextUsed)
}

func (srs *SpacedRepetitionEngine) handleIncorrectAnswer(learnedWord *models.LearnedWord) int {
	if learnedWord.Repetition > 0 {
		learnedWord.Repetition = 0
	}
	return srs.minInterval
}

func (srs *SpacedRepetitionEngine) handleCorrectAnswer(learnedWord *models.LearnedWord, quality AnswerQuality, responseTimeMs int, contextUsed bool) int {
	if learnedWord.EFactor == 0 {
		learnedWord.EFactor = 2.5
	}

	var interval int

	if learnedWord.Repetition == 0 {
		interval = srs.initialInterval
	} else if learnedWord.Repetition == 1 {
		interval = 6
	} else {
		interval = int(math.Round(float64(learnedWord.CurrentInterval) * learnedWord.EFactor))
	}

	interval = srs.applyQualityModifiers(interval, quality, contextUsed)

	interval = srs.limitInterval(interval)

	return interval
}

// applyQualityModifiers применяет модификаторы на основе качества ответа
func (srs *SpacedRepetitionEngine) applyQualityModifiers(
	interval int,
	quality AnswerQuality,
	contextUsed bool,
) int {
	qualityModifier := 1.0
	switch quality {
	case QualityPerfect:
		qualityModifier = srs.easyBonus
	case QualityCorrectHesitation:
		qualityModifier = 1.1
	case QualityCorrectDifficult:
		qualityModifier = 1.0
	}

	contextModifier := 1.0
	if contextUsed {
		contextModifier = 0.9 //уменьшаем интервал
	}

	newInterval := float64(interval) * qualityModifier * contextModifier
	return int(math.Round(newInterval))
}

func (srs *SpacedRepetitionEngine) limitInterval(interval int) int {
	if interval < srs.minInterval {
		return srs.minInterval
	}
	if interval > srs.maxInterval {
		return srs.maxInterval
	}

	return interval
}

func (srs *SpacedRepetitionEngine) CalculateMasteryLevel(learnedWord *models.LearnedWord, quality AnswerQuality) float64 {
	if learnedWord.TimesReviewed == 0 {
		return 0.0
	}

	baseMastery := float64(learnedWord.CorrectAnswers) / float64(learnedWord.TimesReviewed)

	recentModifier := srs.CalculateRecentModifier(quality)

	repetitionModifier := srs.CalculateRepetitionModifier(learnedWord.Repetition)

	mastery := baseMastery * recentModifier * repetitionModifier

	return math.Max(0.0, math.Min(1.0, mastery))
}

// CalculateRecentModifier рассчитывает модификатор на основе последнего ответа
func (srs *SpacedRepetitionEngine) CalculateRecentModifier(quality AnswerQuality) float64 {
	switch quality {
	case QualityPerfect:
		return 1.2
	case QualityCorrectHesitation:
		return 1.1
	case QualityCorrectDifficult:
		return 1.0
	case QualityIncorrectFamiliar:
		return 0.8
	case QualityIncorrectRemembered:
		return 0.6
	case QualityBlackout:
		return 0.4
	default:
		return 1.0
	}
}

// CalculateRepetitionModifier рассчитывает модификатор на основе количества повторений
func (srs *SpacedRepetitionEngine) CalculateRepetitionModifier(repetition int) float64 {
	if repetition == 0 {
		return 0.1
	}
	if repetition == 1 {
		return 0.3
	}
	if repetition == 2 {
		return 0.6
	}
	if repetition <= 5 {
		return 0.8
	}
	if repetition <= 10 {
		return 0.9
	}
	return 1.0
}

func (srs *SpacedRepetitionEngine) GetDueWordsCount(learnedWords []models.LearnedWord) int {
	count := 0
	now := time.Now()

	for _, lw := range learnedWords {
		if lw.NextReviewDate.Before(now) || lw.NextReviewDate.Equal(now) {
			count++
		}
	}
	return count
}

// GetStudyPriority возвращает приоритет изучения слова
func (srs *SpacedRepetitionEngine) GetStudyPriority(learnedWords *models.LearnedWord) float64 {
	now := time.Now()

	// Слова с истекшим сроком повторения имеют высший приоритет
	if learnedWords.NextReviewDate.Before(now) {
		overdueDays := now.Sub(learnedWords.NextReviewDate).Hours() / 24
		return 1000 + overdueDays // Чем больше просрочка, тем выше приоритет
	}

	if learnedWords.MasteryLevel < 0.7 {
		return 500 + (1-learnedWords.MasteryLevel)*100
	}

	return float64(learnedWords.CurrentInterval)
}
