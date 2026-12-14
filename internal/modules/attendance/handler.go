package attendance

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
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

func (h *Handler) ScanQR(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	var req ScanQRRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format scan QR tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.ScanQR(ctx, userID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Absensi QR berhasil dicatat", res)
}

func (h *Handler) GetMyAttendance(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetMyAttendance(ctx, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil ringkasan absensi siswa", res)
}

func (h *Handler) GetMyClassAttendance(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}
	classID := c.Param("classId")
	subjectID := c.Query("subject_id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetMyClassAttendance(ctx, userID, classID, subjectID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil riwayat kehadiran kelas", res)
}

func (h *Handler) CreateLeaveRequest(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	var req CreateLeaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format pengajuan izin tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.CreateLeaveRequest(ctx, userID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "Pengajuan izin berhasil dikirim", res)
}

func (h *Handler) GetClassSessions(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	classID := c.Param("id")
	subjectID := c.Query("subject_id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetClassSessions(ctx, userID, classID, subjectID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil daftar sesi absensi kelas", res)
}

func (h *Handler) CreateSession(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	classID := c.Param("id")

	var req CreateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Payload sesi absensi tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.CreateSession(ctx, userID, classID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "Sesi absensi QR berhasil dibuat", res)
}

func (h *Handler) ToggleSession(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	sessionID := c.Param("sessionId")

	var req ToggleSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		response.Error(c, http.StatusBadRequest, "Payload toggle sesi absensi tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	isActive, err := h.service.ToggleSession(ctx, userID, sessionID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Status QR sesi absensi diperbarui", gin.H{
		"sessionId": sessionID,
		"isActive":  isActive,
	})
}

func (h *Handler) UpdateSessionRecords(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	sessionID := c.Param("sessionId")

	var req UpdateSessionRecordsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Payload pembaruan absensi tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.UpdateSessionRecords(ctx, userID, sessionID, req); err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Catatan kehadiran siswa berhasil disimpan", nil)
}

func (h *Handler) GetClassMatrix(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	classID := c.Param("id")
	subjectID := c.Query("subject_id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetClassMatrix(ctx, userID, classID, subjectID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil rekap absensi kelas", res)
}

func (h *Handler) GetClassLeaveRequests(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	classID := c.Param("id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetClassLeaveRequests(ctx, userID, classID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil daftar pengajuan izin", res)
}

func (h *Handler) ReviewLeaveRequest(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	leaveID := c.Param("id")

	var req ReviewLeaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Payload review izin tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.ReviewLeaveRequest(ctx, userID, leaveID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Status pengajuan izin diperbarui", res)
}

func (h *Handler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrStudentNotFound), errors.Is(err, ErrTeacherNotFound), errors.Is(err, ErrClassNotFound), errors.Is(err, ErrSessionNotFound), errors.Is(err, ErrLeaveRequestNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), nil)
	case errors.Is(err, ErrStudentNotEnrolled), errors.Is(err, ErrTeacherUnauthorized):
		response.Error(c, http.StatusForbidden, err.Error(), nil)
	case errors.Is(err, ErrSessionClosed), errors.Is(err, ErrLocationRequired), errors.Is(err, ErrOutOfLocationRange), errors.Is(err, ErrInvalidAttendanceCode), errors.Is(err, ErrInvalidLeaveType), errors.Is(err, ErrInvalidDateRange), errors.Is(err, ErrLeaveReasonRequired), errors.Is(err, ErrInvalidReviewStatus):
		response.Error(c, http.StatusBadRequest, err.Error(), nil)
	default:
		slog.Error("Terjadi kesalahan internal pada modul Attendance", "error", err.Error(), "path", c.Request.URL.Path)
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", nil)
	}
}
