package teacher_portal

import (
	"context"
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
	return &Handler{
		service: service,
	}
}

// GetMyClasses mengambil daftar kelas yang diajar oleh guru yang sedang login
// @Summary      Get teacher's classes
// @Description  Get a list of classes assigned to the currently authenticated teacher
// @Tags         Teacher Portal
// @Produce      json
// @Success      200 {object} response.DefaultResponse{data=[]TeacherClassResponse}
// @Failure      401 {object} response.DefaultResponse
// @Failure      500 {object} response.DefaultResponse
// @Router       /teacher-portal/classes [get]
// @Security     BearerAuth
func (h *Handler) GetMyClasses(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	classes, err := h.service.GetMyClasses(ctx, userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	// Handle empty array to return [] instead of null in JSON
	if classes == nil {
		classes = []TeacherClassResponse{}
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil kelas Anda", classes)
}

func (h *Handler) GetArchivedClasses(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	classes, err := h.service.GetArchivedClasses(ctx, userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	if classes == nil {
		classes = []ArchivedClassDTO{}
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil arsip kelas Anda", classes)
}

// GetMySchedules mengambil jadwal mengajar (hari ini & mingguan) untuk guru yang sedang login
// @Summary      Get teacher's schedules
// @Description  Get today's and weekly schedule for the authenticated teacher
// @Tags         Teacher Portal
// @Produce      json
// @Success      200 {object} response.DefaultResponse
// @Failure      401 {object} response.DefaultResponse
// @Failure      500 {object} response.DefaultResponse
// @Router       /teacher-portal/schedules [get]
// @Security     BearerAuth
func (h *Handler) GetMySchedules(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	schedules, err := h.service.GetMySchedules(ctx, userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil jadwal Anda", schedules)
}

func (h *Handler) GetProfile(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	profile, err := h.service.GetProfile(ctx, userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil profil guru", profile)
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	var req UpdateTeacherProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format payload request tidak valid: "+err.Error(), nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	updatedProfile, err := h.service.UpdateProfile(ctx, userID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil memperbarui profil Anda", updatedProfile)
}

func (h *Handler) ChangePassword(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format payload kata sandi tidak valid: "+err.Error(), nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.ChangePassword(ctx, userID, req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil memperbarui kata sandi Anda", nil)
}

func (h *Handler) GetHomeroomDashboard(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}
	classID := c.Query("class_id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	res, err := h.service.GetHomeroomDashboard(ctx, userID, classID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil data wali kelas", res)
}

func (h *Handler) CreateHomeroomFeedback(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}
	classID := c.Param("classId")

	var req CreateHomeroomFeedbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format catatan wali kelas tidak valid: "+err.Error(), nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.CreateHomeroomFeedback(ctx, userID, classID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error(), nil)
		return
	}
	response.Success(c, http.StatusCreated, "Catatan wali kelas berhasil disimpan", res)
}

func (h *Handler) GetNotificationPreferences(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetNotificationPreferences(ctx, userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	response.Success(c, http.StatusOK, "Berhasil mengambil preferensi notifikasi", res)
}

func (h *Handler) UpdateNotificationPreferences(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}
	var req NotificationPreferencesDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format preferensi notifikasi tidak valid", nil)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.UpdateNotificationPreferences(ctx, userID, req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	response.Success(c, http.StatusOK, "Preferensi notifikasi berhasil disimpan", res)
}
