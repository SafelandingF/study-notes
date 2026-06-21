package main

import (
	"log"
	"os"
	"study-notes/config"
	"study-notes/handlers"
	"study-notes/middleware"
	"study-notes/models"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	db := config.InitDB("data/study-notes.db")
	config.SetDB(db)
	if err := db.AutoMigrate(
		&models.User{}, &models.Memo{}, &models.Tag{},
		&models.Attachment{}, &models.AISummary{},
	); err != nil {
		log.Fatalf("auto-migrate failed: %v", err)
	}
	if err := os.MkdirAll("data/uploads", 0755); err != nil {
		log.Fatalf("mkdir uploads: %v", err)
	}

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: false,
	}))
	r.Static("/uploads", "data/uploads")

	api := r.Group("/api")
	{
		api.POST("/register", handlers.Register)
		api.POST("/login", handlers.Login)

		auth := api.Group("")
		auth.Use(middleware.JWTAuth())
		{
			auth.GET("/me", handlers.Me)

			auth.GET("/memos", handlers.ListMemos)
			auth.POST("/memos", handlers.CreateMemo)
			auth.GET("/memos/:id", handlers.GetMemo)
			auth.PUT("/memos/:id", handlers.UpdateMemo)
			auth.DELETE("/memos/:id", handlers.DeleteMemo)
			auth.PATCH("/memos/:id/pin", handlers.TogglePin)
			auth.PATCH("/memos/:id/favorite", handlers.ToggleFavorite)

			auth.POST("/upload", handlers.UploadAttachment)

			auth.GET("/tags", handlers.ListTags)
			auth.GET("/stats", handlers.Stats)
			auth.GET("/heatmap", handlers.Heatmap)

			auth.POST("/ai/summary", handlers.AISummary)
			auth.GET("/ai/summary", handlers.ListAISummaries)
		}
	}

	log.Println("server listening on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
