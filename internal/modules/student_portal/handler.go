package student_portal

import (
	"context"
	"errors"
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

func (h *Handler) GetProfile(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetProfile(ctx, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil profil siswa", res)
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	var req UpdateStudentProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format payload profil siswa tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.UpdateProfile(ctx, userID, req)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Berhasil memperbarui profil siswa", res)
}

func (h *Handler) ChangePassword(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format payload kata sandi tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.ChangePassword(ctx, userID, req); err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Berhasil memperbarui kata sandi Anda", nil)
}

func (h *Handler) GetDashboard(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetDashboard(ctx, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil data beranda siswa", res)
}

func (h *Handler) GetMySchedules(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetMySchedules(ctx, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil jadwal siswa", res)
}

func (h *Handler) GetMyClasses(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetMyClasses(ctx, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil daftar kelas siswa", res)
}

func (h *Handler) GetMyClassDetail(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}
	subjectClassID := c.Param("subjectClassId")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetMyClassDetail(ctx, userID, subjectClassID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil detail kelas mapel", res)
}

func (h *Handler) GetMyClassMembers(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}
	subjectClassID := c.Param("subjectClassId")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetMyClassMembers(ctx, userID, subjectClassID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil daftar orang di kelas", res)
}

func (h *Handler) GetMyGrades(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetMyGrades(ctx, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil rekap nilai siswa", res)
}

func (h *Handler) GetReportCard(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetReportCard(ctx, userID)
	if err != nil {
		h.handleError(c, err)
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil rapor siswa", res)
}

func (h *Handler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrStudentNotFound), errors.Is(err, ErrNoActiveAcademicYear), errors.Is(err, ErrClassNotEnrolled):
		response.Error(c, http.StatusNotFound, err.Error(), nil)
	case errors.Is(err, ErrCurrentPasswordReq), errors.Is(err, ErrNewPasswordTooShort), errors.Is(err, ErrNewPasswordTooLong), errors.Is(err, ErrPasswordMismatch), errors.Is(err, ErrInvalidCurrentPassword), errors.Is(err, ErrNewPasswordSameAsOld):
		response.Error(c, http.StatusBadRequest, err.Error(), nil)
	default:
		slog.Error("Terjadi kesalahan internal pada modul Student Portal", "error", err.Error(), "path", c.Request.URL.Path)
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", nil)
	}
}
