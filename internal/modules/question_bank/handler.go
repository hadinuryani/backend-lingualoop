package question_bank

import (
	"errors"
	"log/slog"
	"net/http"

	"backend-lingualoop/internal/middleware"
	"backend-lingualoop/pkg/response"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetBankSoalData(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	topicFilter := c.Query("topic")
	typeFilter := c.Query("type")
	searchQuery := c.Query("q")

	res, err := h.service.GetBankSoalData(ctx, userID, userRole, topicFilter, typeFilter, searchQuery)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil data Bank Soal", res)
}

func (h *Handler) CreateTopic(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req CreateTopicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format request topik tidak valid", nil)
		return
	}

	res, err := h.service.CreateTopic(ctx, userID, userRole, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "Topik berhasil ditambahkan", res)
}

func (h *Handler) UpdateTopic(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))
	topicID := c.Param("id")

	var req CreateTopicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format request topik tidak valid", nil)
		return
	}

	res, err := h.service.UpdateTopic(ctx, userID, userRole, topicID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Topik berhasil diperbarui", res)
}

func (h *Handler) DeleteTopic(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))
	topicID := c.Param("id")

	if err := h.service.DeleteTopic(ctx, userID, userRole, topicID); err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Topik berhasil dihapus", nil)
}

func (h *Handler) CreateQuestion(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req CreateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format butir soal tidak valid", nil)
		return
	}

	res, err := h.service.CreateQuestion(ctx, userID, userRole, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "Butir soal berhasil ditambahkan", res)
}

func (h *Handler) UpdateQuestion(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))
	questionID := c.Param("id")

	var req UpdateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format butir soal tidak valid", nil)
		return
	}

	res, err := h.service.UpdateQuestion(ctx, userID, userRole, questionID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Butir soal berhasil diperbarui", res)
}

func (h *Handler) DeleteQuestion(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))
	questionID := c.Param("id")

	if err := h.service.DeleteQuestion(ctx, userID, userRole, questionID); err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Butir soal berhasil dihapus", nil)
}

func (h *Handler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrUnauthorizedAccess):
		response.Error(c, http.StatusForbidden, err.Error(), nil)

	case errors.Is(err, ErrTopicNotFound), errors.Is(err, ErrQuestionNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), nil)

	case errors.Is(err, ErrTopicAlreadyExists), errors.Is(err, ErrTopicInUse), errors.Is(err, ErrInvalidQuestionType), errors.Is(err, ErrInvalidQuestionData):
		response.Error(c, http.StatusBadRequest, err.Error(), nil)

	default:
		slog.Error("Terjadi kesalahan internal pada modul QuestionBank", "error", err.Error(), "path", c.Request.URL.Path)
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", nil)
	}
}
