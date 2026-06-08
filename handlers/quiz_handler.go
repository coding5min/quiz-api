package handlers

import (
	"context"
	"net/http"
	"strconv"

	"quiz-api/models"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type QuizHandler struct {
	DB *pgxpool.Pool
}

func NewQuizHandler(db *pgxpool.Pool) *QuizHandler {
	return &QuizHandler{
		DB: db,
	}
}

func (h *QuizHandler) GetQuizzes(c *gin.Context) {
	rows, err := h.DB.Query(context.Background(), `
		SELECT id, title, description, created_at
		FROM quizzes
		ORDER BY id
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения викторин"})
		return
	}
	defer rows.Close()

	var quizzes []models.Quiz

	for rows.Next() {
		var quiz models.Quiz

		err := rows.Scan(
			&quiz.ID,
			&quiz.Title,
			&quiz.Description,
			&quiz.CreatedAt,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка чтения данных"})
			return
		}

		quizzes = append(quizzes, quiz)
	}

	c.JSON(http.StatusOK, quizzes)
}

func (h *QuizHandler) GetQuizByID(c *gin.Context) {
	id := c.Param("id")

	var quiz models.Quiz

	err := h.DB.QueryRow(context.Background(), `
		SELECT id, title, description, created_at
		FROM quizzes
		WHERE id = $1
	`, id).Scan(
		&quiz.ID,
		&quiz.Title,
		&quiz.Description,
		&quiz.CreatedAt,
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Викторина не найдена"})
		return
	}

	c.JSON(http.StatusOK, quiz)
}

func (h *QuizHandler) GetQuizQuestions(c *gin.Context) {
	quizID := c.Param("id")

	questionRows, err := h.DB.Query(context.Background(), `
		SELECT id, quiz_id, question_text
		FROM questions
		WHERE quiz_id = $1
		ORDER BY id
	`, quizID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения вопросов"})
		return
	}
	defer questionRows.Close()

	var questions []models.Question

	for questionRows.Next() {
		var question models.Question

		err := questionRows.Scan(
			&question.ID,
			&question.QuizID,
			&question.QuestionText,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка чтения вопроса"})
			return
		}

		answerRows, err := h.DB.Query(context.Background(), `
			SELECT id, question_id, answer_text
			FROM answers
			WHERE question_id = $1
			ORDER BY id
		`, question.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка получения ответов"})
			return
		}

		var answers []models.Answer

		for answerRows.Next() {
			var answer models.Answer

			err := answerRows.Scan(
				&answer.ID,
				&answer.QuestionID,
				&answer.AnswerText,
			)
			if err != nil {
				answerRows.Close()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка чтения ответа"})
				return
			}

			answers = append(answers, answer)
		}

		answerRows.Close()

		question.Answers = answers
		questions = append(questions, question)
	}

	c.JSON(http.StatusOK, questions)
}

func (h *QuizHandler) SubmitQuiz(c *gin.Context) {
	quizIDParam := c.Param("id")

	quizID, err := strconv.ParseInt(quizIDParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID викторины"})
		return
	}

	var request models.SubmitQuizRequest

	err = c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный JSON"})
		return
	}

	score := 0

	for _, userAnswer := range request.Answers {
		var isCorrect bool

		err := h.DB.QueryRow(context.Background(), `
			SELECT is_correct
			FROM answers
			WHERE id = $1 AND question_id = $2
		`, userAnswer.AnswerID, userAnswer.QuestionID).Scan(&isCorrect)

		if err == nil && isCorrect {
			score++
		}
	}

	totalQuestions := 0

	err = h.DB.QueryRow(context.Background(), `
		SELECT COUNT(*)
		FROM questions
		WHERE quiz_id = $1
	`, quizID).Scan(&totalQuestions)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка подсчета вопросов"})
		return
	}

	_, err = h.DB.Exec(context.Background(), `
		INSERT INTO quiz_results 
		(quiz_id, username, score, total_questions)
		VALUES ($1, $2, $3, $4)
	`, quizID, request.Username, score, totalQuestions)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Ошибка сохранения результата"})
		return
	}

	response := models.SubmitQuizResponse{
		Username:       request.Username,
		Score:          score,
		TotalQuestions: totalQuestions,
	}

	c.JSON(http.StatusOK, response)
}