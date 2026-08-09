package question_bank

import "time"

type OptionDTO struct {
	Key   string  `json:"key"`
	Text  string  `json:"text"`
	Image *string `json:"image,omitempty"`
}

type QuestionDTO struct {
	ID            string      `json:"id"`
	TeacherID     string      `json:"teacher_id"`
	TopicID       string      `json:"topic_id"`
	TopicName     string      `json:"bab"`
	QuestionType  string      `json:"type"`
	QuestionText  string      `json:"question"`
	QuestionImage string      `json:"question_image,omitempty"`
	Options       []OptionDTO `json:"options,omitempty"`
	CorrectAnswer string      `json:"correctKey,omitempty"`
	AnswerGuide   string      `json:"essayGuide,omitempty"`
	Points        int         `json:"weight"`
	CreatedAt     time.Time   `json:"created_at"`
}

type TopicDTO struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	QuestionsCount int    `json:"questions_count"`
}

type CreateTopicRequest struct {
	Name string `json:"name" binding:"required"`
}

type UpdateTopicRequest struct {
	Name string `json:"name" binding:"required"`
}

type CreateQuestionRequest struct {
	TopicID       string      `json:"topic_id,omitempty"`
	TopicName     string      `json:"bab,omitempty"`
	QuestionType  string      `json:"type" binding:"required"`
	QuestionText  string      `json:"question" binding:"required"`
	QuestionImage string      `json:"question_image,omitempty"`
	Options       []OptionDTO `json:"options,omitempty"`
	CorrectAnswer string      `json:"correctKey,omitempty"`
	AnswerGuide   string      `json:"essayGuide,omitempty"`
	Points        int         `json:"weight"`
}

type UpdateQuestionRequest struct {
	TopicID       string      `json:"topic_id,omitempty"`
	TopicName     string      `json:"bab,omitempty"`
	QuestionType  string      `json:"type" binding:"required"`
	QuestionText  string      `json:"question" binding:"required"`
	QuestionImage string      `json:"question_image,omitempty"`
	Options       []OptionDTO `json:"options,omitempty"`
	CorrectAnswer string      `json:"correctKey,omitempty"`
	AnswerGuide   string      `json:"essayGuide,omitempty"`
	Points        int         `json:"weight"`
}

type QuestionBankListResponse struct {
	Topics    []TopicDTO    `json:"topics"`
	Questions []QuestionDTO `json:"questions"`
	Total     int           `json:"total"`
}
