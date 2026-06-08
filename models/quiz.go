package models

import "time"

type Quiz struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type Question struct {
	ID           int64    `json:"id"`
	QuizID       int64    `json:"quiz_id"`
	QuestionText string   `json:"question_text"`
	Answers      []Answer `json:"answers"`
}

type Answer struct {
	ID         int64  `json:"id"`
	QuestionID int64  `json:"question_id"`
	AnswerText string `json:"answer_text"`
}

type SubmitAnswer struct {
	QuestionID int64 `json:"question_id"`
	AnswerID   int64 `json:"answer_id"`
}

type SubmitQuizRequest struct {
	Username string         `json:"username"`
	Answers  []SubmitAnswer `json:"answers"`
}

type SubmitQuizResponse struct {
	Username       string `json:"username"`
	Score          int    `json:"score"`
	TotalQuestions int    `json:"total_questions"`
}