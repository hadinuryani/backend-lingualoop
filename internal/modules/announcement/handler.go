package announcement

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

// GetClassAnnouncements mengambil daftar pengumuman kelas (dengan pagination)
// @Summary      Get class announcements
// @Description  Get paginated list of announcements for a class
// @Tags         Announcements
// @Produce      json
// @Param        id     path      string  true   "Class ID"
// @Param        page   query     int     false  "Page number"     default(1)
// @Param        limit  query     int     false  "Items per page"  default(20)
// @Success      200  {object}  response.DefaultResponse{data=PaginatedAnnouncementsResponse}
// @Failure      400  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /classes/{id}/announcements [get]
// @Security     BearerAuth
func (h *Handler) GetClassAnnouncements(c *gin.Context) {
	classID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	page, limit, err := parsePagination(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	subjectID := c.Query("subject_id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	res, err := h.service.GetClassAnnouncements(ctx, classID, userID, userRole, page, limit, subjectID)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil pengumuman kelas", res)
}

// GetAnnouncementByID mengambil 1 pengumuman spesifik
// @Summary      Get announcement by ID
// @Description  Get a single announcement detail by ID
// @Tags         Announcements
// @Produce      json
// @Param        id   path      string  true  "Announcement ID"
// @Success      200  {object}  response.DefaultResponse{data=AnnouncementResponse}
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      404  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /announcements/{id} [get]
// @Security     BearerAuth
func (h *Handler) GetAnnouncementByID(c *gin.Context) {
	annID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	res, err := h.service.GetAnnouncementByID(ctx, annID, userID, userRole)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil rincian pengumuman", res)
}

// CreateAnnouncement membuat pengumuman baru di kelas
// @Summary      Create class announcement
// @Description  Create a new announcement for a class (Teacher & Admin only)
// @Tags         Announcements
// @Accept       json
// @Produce      json
// @Param        id    path      string                     true  "Class ID"
// @Param        body  body      CreateAnnouncementRequest  true  "Announcement Payload"
// @Success      201  {object}  response.DefaultResponse{data=AnnouncementResponse}
// @Failure      400  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /classes/{id}/announcements [post]
// @Security     BearerAuth
func (h *Handler) CreateAnnouncement(c *gin.Context) {
	classID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req CreateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format input tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	res, err := h.service.CreateAnnouncement(ctx, classID, userID, userRole, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "Pengumuman berhasil diterbitkan", res)
}

// UpdateAnnouncement mengedit pengumuman yang sudah ada
// @Summary      Update announcement
// @Description  Update announcement content, attachments, or poll
// @Tags         Announcements
// @Accept       json
// @Produce      json
// @Param        id    path      string                     true  "Announcement ID"
// @Param        body  body      UpdateAnnouncementRequest  true  "Update Payload"
// @Success      200  {object}  response.DefaultResponse{data=AnnouncementResponse}
// @Failure      400  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      404  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /announcements/{id} [put]
// @Security     BearerAuth
func (h *Handler) UpdateAnnouncement(c *gin.Context) {
	annID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req UpdateAnnouncementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format input tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	res, err := h.service.UpdateAnnouncement(ctx, annID, userID, userRole, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Pengumuman berhasil diperbarui", res)
}

// DeleteAnnouncement menghapus pengumuman (soft delete)
// @Summary      Delete announcement
// @Description  Delete an announcement by ID
// @Tags         Announcements
// @Produce      json
// @Param        id   path      string  true  "Announcement ID"
// @Success      200  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      404  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /announcements/{id} [delete]
// @Security     BearerAuth
func (h *Handler) DeleteAnnouncement(c *gin.Context) {
	annID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	if err := h.service.DeleteAnnouncement(ctx, annID, userID, userRole); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Pengumuman berhasil dihapus", nil)
}

// GetAnnouncementComments mengambil komentar terpaginasi untuk suatu pengumuman
// @Summary      Get announcement comments
// @Description  Get paginated comments for an announcement
// @Tags         Announcements
// @Produce      json
// @Param        id     path      string  true   "Announcement ID"
// @Param        page   query     int     false  "Page number"     default(1)
// @Param        limit  query     int     false  "Items per page"  default(20)
// @Success      200  {object}  response.DefaultResponse{data=PaginatedCommentsResponse}
// @Failure      400  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      404  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /announcements/{id}/comments [get]
// @Security     BearerAuth
func (h *Handler) GetAnnouncementComments(c *gin.Context) {
	annID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	page, limit, err := parsePagination(c)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	res, err := h.service.GetAnnouncementComments(ctx, annID, userID, userRole, page, limit)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil komentar pengumuman", res)
}

// AddComment menambahkan komentar baru pada pengumuman
// @Summary      Add comment to announcement
// @Description  Post a comment or reply to an announcement
// @Tags         Announcements
// @Accept       json
// @Produce      json
// @Param        id    path      string                true  "Announcement ID"
// @Param        body  body      CreateCommentRequest  true  "Comment Payload"
// @Success      201  {object}  response.DefaultResponse{data=CommentDTO}
// @Failure      400  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      404  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /announcements/{id}/comments [post]
// @Security     BearerAuth
func (h *Handler) AddComment(c *gin.Context) {
	annID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format input tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	comment, err := h.service.AddComment(ctx, annID, userID, userRole, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "Komentar berhasil ditambahkan", comment)
}

// DeleteComment menghapus komentar
// @Summary      Delete comment
// @Description  Delete a comment by ID
// @Tags         Announcements
// @Produce      json
// @Param        commentId  path      string  true  "Comment ID"
// @Success      200        {object}  response.DefaultResponse
// @Failure      401        {object}  response.DefaultResponse
// @Failure      403        {object}  response.DefaultResponse
// @Failure      404        {object}  response.DefaultResponse
// @Failure      500        {object}  response.DefaultResponse
// @Router       /announcements/comments/{commentId} [delete]
// @Security     BearerAuth
func (h *Handler) DeleteComment(c *gin.Context) {
	commentID := c.Param("commentId")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	if err := h.service.DeleteComment(ctx, commentID, userID, userRole); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Komentar berhasil dihapus", nil)
}

func (h *Handler) UpdateComment(c *gin.Context) {
	commentID := c.Param("commentId")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format input tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	updated, err := h.service.UpdateComment(ctx, commentID, userID, userRole, req.Content)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Komentar berhasil diperbarui", updated)
}

// VotePoll memberikan suara / vote pada polling pengumuman
// @Summary      Vote on poll
// @Description  Submit vote for a poll option in an announcement
// @Tags         Announcements
// @Accept       json
// @Produce      json
// @Param        pollId  path      string           true  "Poll ID"
// @Param        body    body      VotePollRequest  true  "Vote Payload"
// @Success      200     {object}  response.DefaultResponse
// @Failure      400     {object}  response.DefaultResponse
// @Failure      401     {object}  response.DefaultResponse
// @Failure      403     {object}  response.DefaultResponse
// @Failure      404     {object}  response.DefaultResponse
// @Failure      500     {object}  response.DefaultResponse
// @Router       /announcements/polls/{pollId}/vote [post]
// @Security     BearerAuth
func (h *Handler) VotePoll(c *gin.Context) {
	pollID := c.Param("pollId")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req VotePollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format input tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	if err := h.service.VotePoll(ctx, pollID, req.OptionID, userID, userRole); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil memberikan suara", nil)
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
	case errors.Is(err, context.DeadlineExceeded):
		response.Error(c, http.StatusGatewayTimeout, "Proses membutuhkan waktu terlalu lama (request timeout)", nil)

	case errors.Is(err, ErrUnauthorizedAccess), errors.Is(err, ErrAnnouncementForbidden), errors.Is(err, ErrAnnouncementCreateForbidden), errors.Is(err, ErrCommentForbidden):
		response.Error(c, http.StatusForbidden, err.Error(), nil)

	case errors.Is(err, ErrAnnouncementNotFound), errors.Is(err, ErrCommentNotFound), errors.Is(err, ErrPollNotFound), errors.Is(err, ErrOptionNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), nil)

	case errors.Is(err, ErrPollHasVotes), errors.Is(err, ErrInvalidAnnouncementContent), errors.Is(err, ErrInvalidParentComment):
		response.Error(c, http.StatusBadRequest, err.Error(), nil)

	default:
		// Log raw internal database error securely using slog (Server Side only)
		slog.Error("Unhandled announcement module internal error", "error", err)

		// Never expose raw SQL internal database errors to client
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", nil)
	}
}
