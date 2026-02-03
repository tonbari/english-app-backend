package main

import (
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/tonbari/english-app-backend/internal/config"
	"github.com/tonbari/english-app-backend/internal/handlers"
	"github.com/tonbari/english-app-backend/internal/middleware"
	"github.com/tonbari/english-app-backend/internal/repository"
	"github.com/tonbari/english-app-backend/internal/service"
	"github.com/tonbari/english-app-backend/pgk/database"
)

func main() {
	cfg := config.Load()

	db, err := database.NewDB(*cfg)
	if err != nil {
		log.Fatal("Failed to connect to database", err)
	}

	db.Migrations()

	jwtService := service.NewJwtService(cfg.JwtSecret)

	userRepository := repository.NewUserRepository(db.DB)
	progressRepository := repository.NewProgressRepository(db.DB)
	wordRepository := repository.NewWordRepository(db.DB)
	learnedWordsRepository := repository.NewLearnedWordsRepository(db.DB)
	achievementRepository := repository.NewAchievementRepository(db.DB)
	userAchivRepository := repository.NewUserAchievementRepository(db.DB)
	userQuestRepository := repository.NewUserQuestRepository(db.DB)
	questRepository := repository.NewQuestRepository(db.DB)

	userService := service.NewUserService(userRepository, progressRepository)
	wordService := service.NewWordService(wordRepository, learnedWordsRepository, progressRepository)
	achievService := service.NewAchievementService(achievementRepository, userAchivRepository, userRepository, progressRepository)
	questService := service.NewQuestService(userQuestRepository, questRepository, progressRepository)

	authHandler := handlers.NewAuthHandler(userService, jwtService)
	userHandler := handlers.NewUserHandler(userService)
	wordHandler := handlers.NewWordHandler(wordService)
	achievHanler := handlers.NewAchievementHandler(achievService)
	questHandler := handlers.NewQuestHandler(questService)

	router := gin.Default()

	router.Use(cors.Default())

	public := router.Group("/api/v1")
	{
		public.POST("/login", authHandler.Login)
		public.POST("/register", authHandler.Register)
	}

	protected := router.Group("/api/v1")
	protected.Use(middleware.AuthMiddleware(jwtService))
	{
		protected.GET("/profile", userHandler.GetProfile)

		protected.GET("/study/plan", wordHandler.GetStudyPlan)
		protected.POST("/words/learn", wordHandler.MarkWordAsLearned)
		protected.POST("words/review", wordHandler.ProcessReview)
		protected.GET("/words/quiz", wordHandler.GetQuizWords)

		protected.GET("/achievements", achievHanler.GetUserAchievements)
		protected.POST("/achievements/:id/claim", achievHanler.ClaimAchievementReward)

		protected.GET("/quests", questHandler.GetDailyQuests)
		protected.POST("/quests/:id/claim", questHandler.ClaimQuestReward)
	}

	log.Printf("Server started on port %s", cfg.ServerPort)
	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Failed to start server", err)
	}
}
