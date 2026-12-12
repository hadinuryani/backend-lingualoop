package assignment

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

// GetClassAssignments mengambil daftar tugas/soal di suatu kelas
// @Summary      Get class assignments
// @Description  Get paginated list of assignments for a class
// @Tags         Assignments
// @Produce      json
// @Param        id     path      string  true   "Class ID"
// @Param        page   query     int     false  "Page number"     default(1)
// @Param        limit  query     int     false  "Items per page"  default(20)
// @Success      200  {object}  response.DefaultResponse{data=PaginatedAssignmentsResponse}
// @Failure      400  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /classes/{id}/assignments [get]
// @Security     BearerAuth
func (h *Handler) GetClassAssignments(c *gin.Context) {
	classID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	page, limit, err := parsePagination(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	subjectID := c.Query("subject_id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetClassAssignments(ctx, classID, userID, userRole, page, limit, subjectID)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil daftar tugas/soal", res)
}

// GetAssignmentByID mengambil detail 1 tugas/soal
// @Summary      Get assignment by ID
// @Description  Get assignment details and questions by ID
// @Tags         Assignments
// @Produce      json
// @Param        id   path      string  true  "Assignment ID"
// @Success      200  {object}  response.DefaultResponse{data=AssignmentResponse}
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      404  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /assignments/{id} [get]
// @Security     BearerAuth
func (h *Handler) GetAssignmentByID(c *gin.Context) {
	assID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetAssignmentByID(ctx, assID, userID, userRole)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil detail tugas/soal", res)
}

// CreateAssignment membuat tugas/soal baru
// @Summary      Create class assignment
// @Description  Create a new assignment for a class (Teacher & Admin only)
// @Tags         Assignments
// @Accept       json
// @Produce      json
// @Param        id    path      string                   true  "Class ID"
// @Param        body  body      CreateAssignmentRequest  true  "Assignment Payload"
// @Success      201  {object}  response.DefaultResponse{data=AssignmentResponse}
// @Failure      400  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /classes/{id}/assignments [post]
// @Security     BearerAuth
func (h *Handler) CreateAssignment(c *gin.Context) {
	classID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req CreateAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format input tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.CreateAssignment(ctx, classID, userID, userRole, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "Tugas/soal berhasil ditambahkan", res)
}

// UpdateAssignment memperbarui tugas/soal
// @Summary      Update assignment
// @Description  Update assignment details and questions
// @Tags         Assignments
// @Accept       json
// @Produce      json
// @Param        id    path      string                   true  "Assignment ID"
// @Param        body  body      UpdateAssignmentRequest  true  "Update Payload"
// @Success      200  {object}  response.DefaultResponse{data=AssignmentResponse}
// @Failure      400  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      404  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /assignments/{id} [put]
// @Security     BearerAuth
func (h *Handler) UpdateAssignment(c *gin.Context) {
	assID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req UpdateAssignmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format input tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.UpdateAssignment(ctx, assID, userID, userRole, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Tugas/soal berhasil diperbarui", res)
}

// DeleteAssignment menghapus tugas/soal (soft delete)
// @Summary      Delete assignment
// @Description  Delete assignment by ID
// @Tags         Assignments
// @Produce      json
// @Param        id   path      string  true  "Assignment ID"
// @Success      200  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      404  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /assignments/{id} [delete]
// @Security     BearerAuth
func (h *Handler) DeleteAssignment(c *gin.Context) {
	assID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.DeleteAssignment(ctx, assID, userID, userRole); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Tugas/soal berhasil dihapus", nil)
}

func (h *Handler) UpdateAssignmentStatus(c *gin.Context) {
	assID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req UpdateAssignmentStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format status tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.UpdateAssignmentStatus(ctx, assID, userID, userRole, req.Status)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Status tugas berhasil diperbarui", res)
}
func (h *Handler) GetAssignmentComments(c *gin.Context) {
	assID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	page, limit, err := parsePagination(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetAssignmentComments(ctx, assID, userID, userRole, page, limit)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil komentar tugas", res)
}

func (h *Handler) AddComment(c *gin.Context) {
	assID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format input komentar tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.AddComment(ctx, assID, userID, userRole, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "Komentar tugas berhasil ditambahkan", res)
}

func (h *Handler) UpdateComment(c *gin.Context) {
	commentID := c.Param("commentId")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req UpdateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format input komentar tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.UpdateComment(ctx, commentID, userID, userRole, req.Content)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Komentar tugas berhasil diperbarui", res)
}

func (h *Handler) DeleteComment(c *gin.Context) {
	commentID := c.Param("commentId")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.DeleteComment(ctx, commentID, userID, userRole); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Komentar tugas berhasil dihapus", nil)
}

func parsePagination(c *gin.Context) (int, int, error) {
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "20")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		return 0, 0, errors.New("parameter page harus berupa angka positif")
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		return 0, 0, errors.New("parameter limit harus berupa angka positif")
	}

	return page, limit, nil
}

func handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrUnauthorizedAccess), errors.Is(err, ErrAssignmentForbidden), errors.Is(err, ErrAssignmentCreateForbidden), errors.Is(err, ErrTeacherNotAssignedToClass), errors.Is(err, ErrCommentForbidden):
		response.Error(c, http.StatusForbidden, err.Error(), nil)

	case errors.Is(err, ErrAssignmentNotFound), errors.Is(err, ErrAcademicYearNotFound), errors.Is(err, ErrCommentNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), nil)

	case errors.Is(err, ErrInvalidAssignmentTitle), errors.Is(err, ErrInvalidDeadline), errors.Is(err, ErrAcademicYearInvalid), errors.Is(err, ErrSubjectRequired), errors.Is(err, ErrInvalidPassingScore), errors.Is(err, ErrInvalidQuestionText), errors.Is(err, ErrInvalidQuestionType), errors.Is(err, ErrInvalidQuestionOptions), errors.Is(err, ErrInvalidCorrectAnswer), errors.Is(err, ErrInvalidQuestionPoints), errors.Is(err, ErrInvalidCommentContent), errors.Is(err, ErrInvalidParentComment), errors.Is(err, ErrInvalidStatus):
		response.Error(c, http.StatusBadRequest, err.Error(), nil)

	default:
		slog.Error("Unhandled assignment module internal error", "error", err)
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", nil)
	}
}
