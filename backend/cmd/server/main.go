package main

import (
	"log"

	"github.com/amazinum/test_task_doit/config"
	"github.com/amazinum/test_task_doit/internal/handlers"
	"github.com/amazinum/test_task_doit/internal/middleware"
	"github.com/amazinum/test_task_doit/internal/services"
	"github.com/amazinum/test_task_doit/internal/storage"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env from project root (one level up from backend/)
	if err := godotenv.Load("../.env"); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()
	if cfg.OpenAIKey == "" {
		log.Fatal("OPENAI_API_KEY is required")
	}
	if cfg.OpenTripMapKey == "" {
		log.Fatal("OPENTRIPMAP_API_KEY is required")
	}

	store := storage.NewStore()

	openaiSvc := services.NewOpenAIService(cfg.OpenAIKey, cfg.PlanningModel)
	tripmapSvc := services.NewOpenTripMapService(cfg.OpenTripMapKey)
	travelSvc := services.NewTravelService(openaiSvc, tripmapSvc, store)

	chatHandler := handlers.NewChatHandler(travelSvc)
	sessionsHandler := handlers.NewSessionsHandler(store)

	r := gin.Default()
	r.Use(middleware.CORS())

	api := r.Group("/api/v1")
	{
		api.GET("/health", handlers.Health)
		api.POST("/chat", chatHandler.Handle)
		api.GET("/sessions", sessionsHandler.List)
		api.GET("/sessions/:id", sessionsHandler.Get)
	}

	log.Printf("Server starting on %s", cfg.Addr)
	if err := r.Run(cfg.Addr); err != nil {
		log.Fatal(err)
	}
}
