package service

import (
	"time"

	"github.com/tonbari/english-app-backend/internal/models"
	"github.com/tonbari/english-app-backend/internal/repository"
	"github.com/tonbari/english-app-backend/pgk/srs"
)

type WordService struct {
	wordRepository         *repository.WordRepository
	learnedWordsRepository *repository.LearnedWordsRepository
	progressRepository     *repository.ProgressRepository
	srsEngine              *srs.SpacedRepetitionEngine
}

func NewWordService(
	wordRepository *repository.WordRepository,
	learnedWordsRepository *repository.LearnedWordsRepository,
	progressRepository *repository.ProgressRepository,
) *WordService {
	return &WordService{
		wordRepository:         wordRepository,
		learnedWordsRepository: learnedWordsRepository,
		progressRepository:     progressRepository,
		srsEngine:              srs.NewSpacedRepetitionEngine()}
}

type StudyPlan struct {
	NewWords       []models.Word        `json:"new_words"`
	WordsForReview []models.LearnedWord `json:"words_for_review"`
	Stats          StudyStats           `json:"stats"`
}

type StudyStats struct {
	LearnedWords int `json:"learned_words"`
	DueWords     int `json:"due_words"`
	NewWords     int `json:"new_words"`
}

// GetStudyPlan получить план обучения для пользователя
func (ws *WordService) GetStudyPlan(userID uint) (*StudyPlan, error) {
	newWords, err := ws.wordRepository.FindNewWords(userID, 10)
	if err != nil {
		return nil, err
	}

	wordsForReview, err := ws.wordRepository.FindWordsForReview(userID, 20)
	if err != nil {
		return nil, err
	}

	learnedCount, _ := ws.learnedWordsRepository.GetLearnedWordsCount(userID)
	dueCount, _ := ws.learnedWordsRepository.GetDueWordsCount(userID)

	return &StudyPlan{
		NewWords:       newWords,
		WordsForReview: wordsForReview,
		Stats: StudyStats{
			LearnedWords: int(learnedCount),
			DueWords:     int(dueCount),
			NewWords:     len(newWords),
		},
	}, nil
}

func (ws *WordService) MarkWordAsLearned(userID, wordID uint) error {
	learnedWord := &models.LearnedWord{
		UserID:         userID,
		WordID:         wordID,
		TimesReviewed:  0,
		CorrectAnswers: 0,
		MasteryLevel:   0.0,
		NextReviewDate: time.Now().Add(24 * time.Hour),
		FirstLearnedAt: time.Now(),
		LastReviewDate: time.Now(),
	}

	if err := ws.learnedWordsRepository.CreateOrUpdate(learnedWord); err != nil {
		return err
	}

	return ws.UpdateUserProgress(userID)
}

func (ws *WordService) UpdateUserProgress(userID uint) error {
	progress, err := ws.progressRepository.GetUserProgress(userID)
	if err != nil {
		return err
	}

	learnedCount, err := ws.learnedWordsRepository.GetLearnedWordsCount(userID)
	if err != nil {
		return err
	}

	progress.TotalWordsLearned = int(learnedCount)
	return ws.progressRepository.UpdateProgress(progress)
}

func (ws *WordService) ProcessWordReview(userID, wordID uint, quality srs.AnswerQuality, responseTime int) error {
	learnedWord, err := ws.learnedWordsRepository.FindByUserAndWord(userID, wordID)
	if err != nil {
		return err
	}

	ws.srsEngine.ProcessReview(learnedWord, quality, false, responseTime)
	if err := ws.learnedWordsRepository.CreateOrUpdate(learnedWord); err != nil {
		return err
	}

	if quality >= srs.QualityCorrectDifficult {
		return ws.UpdateUserProgress(userID)
	}

	return nil
}

func (ws *WordService) GetWordsForQuiz(userID uint, count int) ([]models.Word, error) {
	newWords, _ := ws.wordRepository.FindNewWords(userID, count/2)
	reviewWords, _ := ws.wordRepository.FindWordsForReview(userID, count/2)

	var words []models.Word
	for _, lw := range reviewWords {
		words = append(words, *lw.Word)
	}
	words = append(words, newWords...)

	return words, nil
}
