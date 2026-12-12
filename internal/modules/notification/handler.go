package notification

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

func (h *Handler) GetMyNotifications(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}
	filter := c.DefaultQuery("filter", "all")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetMyNotifications(ctx, userID, filter)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil daftar notifikasi", res)
}

func (h *Handler) MarkAsRead(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}
	notifID := c.Param("id")

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.MarkAsRead(ctx, userID, notifID); err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Notifikasi ditandai sudah dibaca", nil)
}

func (h *Handler) MarkAllAsRead(c *gin.Context) {
	userID := c.GetString(middleware.CtxUserID)
	if userID == "" {
		response.Error(c, http.StatusUnauthorized, "User ID tidak ditemukan di context", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.MarkAllAsRead(ctx, userID); err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Semua notifikasi ditandai sudah dibaca", nil)
}

func (h *Handler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrStudentNotFound), errors.Is(err, ErrNotificationNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), nil)
	default:
		slog.Error("Terjadi kesalahan internal pada modul Notification", "error", err.Error(), "path", c.Request.URL.Path)
		response.Error(c, http.StatusInternalServerError, "Terjadi kesalahan internal pada server", nil)
	}
}
