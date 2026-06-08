package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"quiz-api/database"
	"quiz-api/handlers"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env файл не найден, читаем переменные окружения из системы")
	}

	db, err := database.Connect()
	if err != nil {
		log.Fatal("Ошибка подключения к PostgreSQL:", err)
	}
	defer db.Close()

	err = db.Ping(context.Background())
	if err != nil {
		log.Fatal("PostgreSQL не отвечает:", err)
	}

	log.Println("PostgreSQL подключен")

	quizHandler := handlers.NewQuizHandler(db)

	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Quiz API работает",
		})
	})

	api := r.Group("/api")
	{
		api.GET("/quizzes", quizHandler.GetQuizzes)
		api.GET("/quizzes/:id", quizHandler.GetQuizByID)
		api.GET("/quizzes/:id/questions", quizHandler.GetQuizQuestions)
		api.POST("/quizzes/:id/submit", quizHandler.SubmitQuiz)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	err = r.Run(":" + port)
	if err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
}