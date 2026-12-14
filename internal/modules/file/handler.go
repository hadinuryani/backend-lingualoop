package file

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
	return &Handler{service: service}
}

// UploadImage handles image upload specifically
func (h *Handler) UploadImage(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxImageSize+1<<20)
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "File tidak ditemukan atau melebihi batas ukuran", nil)
		return
	}
	defer file.Close()

	resourceType := c.PostForm("resource_type")
	if resourceType == "" {
		response.Error(c, http.StatusBadRequest, "resource_type wajib diisi", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	var uploadedBy *string
	if userID := c.GetString(middleware.CtxUserID); userID != "" {
		uploadedBy = &userID
	}

	res, err := h.service.UploadImage(ctx, file, header, resourceType, uploadedBy)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == ErrInvalidFileType || err == ErrFileTooLarge {
			statusCode = http.StatusBadRequest
		}
		response.Error(c, statusCode, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusCreated, "Berhasil mengunggah file", res)
}

// UploadFile handles general file upload (images, PDFs, documents, media) for authenticated users
func (h *Handler) UploadFile(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, MaxFileSize+1<<20)
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, "File tidak ditemukan atau melebihi batas ukuran", nil)
		return
	}
	defer file.Close()

	resourceType := c.PostForm("resource_type")
	if resourceType == "" {
		resourceType = "general"
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	var uploadedBy *string
	if userID := c.GetString(middleware.CtxUserID); userID != "" {
		uploadedBy = &userID
	}

	res, err := h.service.UploadFile(ctx, file, header, resourceType, uploadedBy)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == ErrInvalidFileType || err == ErrFileTooLarge {
			statusCode = http.StatusBadRequest
		}
		response.Error(c, statusCode, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusCreated, "Berhasil mengunggah file", res)
}
