package gradebook

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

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

func (h *Handler) GetClassGradebook(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	classID := c.Param("id")
	subjectID := c.Query("subject_id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	res, err := h.service.GetClassGradebook(ctx, classID, userID, userRole, subjectID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil rekap nilai kelas", res)
}

func (h *Handler) GetAssignmentSubmissions(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	assignmentID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))
	page, limit := parsePaginationParams(c)
	statusFilter := c.Query("status")

	res, err := h.service.GetAssignmentSubmissions(ctx, assignmentID, userID, userRole, page, limit, statusFilter)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil daftar pengerjaan tugas", res)
}

func (h *Handler) GetSubmissionByID(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	submissionID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	res, err := h.service.GetSubmissionByID(ctx, submissionID, userID, userRole)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil detail pengerjaan tugas", res)
}

func (h *Handler) GradeSubmission(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	submissionID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req GradeSubmissionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Payload request penilaian tidak valid", nil)
		return
	}

	res, err := h.service.GradeSubmission(ctx, submissionID, userID, userRole, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil memberikan nilai tugas siswa", res)
}

func (h *Handler) SubmitAssignment(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	assignmentID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req SubmitAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Payload pengiriman jawaban tidak valid", nil)
		return
	}

	res, err := h.service.SubmitAssignment(ctx, assignmentID, userID, userRole, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "Berhasil mengumpulkan jawaban tugas", res)
}

func (h *Handler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrUnauthorizedAccess), errors.Is(err, ErrGradeForbidden):
		response.Error(c, http.StatusForbidden, err.Error(), nil)

	case errors.Is(err, ErrGradebookClassNotFound), errors.Is(err, ErrSubmissionNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), nil)

	case errors.Is(err, ErrInvalidGradeScore), errors.Is(err, ErrInvalidQuestionScore), errors.Is(err, ErrInvalidQuestion), errors.Is(err, ErrPartialGradingNotAllowed), errors.Is(err, ErrDuplicateQuestionGrade), errors.Is(err, ErrAnswerNotFound), errors.Is(err, ErrEmptySubmission), errors.Is(err, ErrDuplicateAnswer), errors.Is(err, ErrAssignmentClosed), errors.Is(err, ErrAssignmentNotPublished), errors.Is(err, ErrAlreadySubmitted), errors.Is(err, ErrAlreadyGraded):
		response.Error(c, http.StatusBadRequest, err.Error(), nil)

	default:
		slog.Error("Terjadi kesalahan internal pada modul Gradebook", "error", err.Error(), "path", c.Request.URL.Path)
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", nil)
	}
}

func parsePaginationParams(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	return page, limit
}
