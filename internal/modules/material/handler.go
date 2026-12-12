package material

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

// GetClassMaterials mengambil daftar materi pelajaran di suatu kelas
// @Summary      Get class materials
// @Description  Get paginated list of materials and topics for a class
// @Tags         Materials
// @Produce      json
// @Param        id     path      string  true   "Class ID"
// @Param        page   query     int     false  "Page number"     default(1)
// @Param        limit  query     int     false  "Items per page"  default(20)
// @Success      200  {object}  response.DefaultResponse{data=PaginatedMaterialsResponse}
// @Failure      400  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /classes/{id}/materials [get]
// @Security     BearerAuth
func (h *Handler) GetClassMaterials(c *gin.Context) {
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

	res, err := h.service.GetClassMaterials(ctx, classID, userID, userRole, page, limit, subjectID)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil materi pelajaran", res)
}

// GetMaterialByID mengambil detail 1 materi pelajaran
// @Summary      Get material by ID
// @Description  Get material details by ID
// @Tags         Materials
// @Produce      json
// @Param        id   path      string  true  "Material ID"
// @Success      200  {object}  response.DefaultResponse{data=MaterialResponse}
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      404  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /materials/{id} [get]
// @Security     BearerAuth
func (h *Handler) GetMaterialByID(c *gin.Context) {
	matID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.GetMaterialByID(ctx, matID, userID, userRole)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil detail materi", res)
}

// CreateMaterial membuat materi pelajaran baru
// @Summary      Create class material
// @Description  Create a new material for a class (Teacher & Admin only)
// @Tags         Materials
// @Accept       json
// @Produce      json
// @Param        id    path      string                 true  "Class ID"
// @Param        body  body      CreateMaterialRequest  true  "Material Payload"
// @Success      201  {object}  response.DefaultResponse{data=MaterialResponse}
// @Failure      400  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /classes/{id}/materials [post]
// @Security     BearerAuth
func (h *Handler) CreateMaterial(c *gin.Context) {
	classID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req CreateMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format input tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.CreateMaterial(ctx, classID, userID, userRole, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "Materi pelajaran berhasil ditambahkan", res)
}

// UpdateMaterial memperbarui materi pelajaran
// @Summary      Update material
// @Description  Update material details and attachments
// @Tags         Materials
// @Accept       json
// @Produce      json
// @Param        id    path      string                 true  "Material ID"
// @Param        body  body      UpdateMaterialRequest  true  "Update Payload"
// @Success      200  {object}  response.DefaultResponse{data=MaterialResponse}
// @Failure      400  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      404  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /materials/{id} [put]
// @Security     BearerAuth
func (h *Handler) UpdateMaterial(c *gin.Context) {
	matID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req UpdateMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format input tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.UpdateMaterial(ctx, matID, userID, userRole, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Materi pelajaran berhasil diperbarui", res)
}

// DeleteMaterial menghapus materi pelajaran (soft delete)
// @Summary      Delete material
// @Description  Delete material by ID
// @Tags         Materials
// @Produce      json
// @Param        id   path      string  true  "Material ID"
// @Success      200  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      404  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /materials/{id} [delete]
// @Security     BearerAuth
func (h *Handler) DeleteMaterial(c *gin.Context) {
	matID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.DeleteMaterial(ctx, matID, userID, userRole); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Materi pelajaran berhasil dihapus", nil)
}

// CreateTopic membuat topik baru untuk kelas
// @Summary      Create topic
// @Description  Create a new topic for class materials (Teacher & Admin only)
// @Tags         Materials
// @Accept       json
// @Produce      json
// @Param        id    path      string              true  "Class ID"
// @Param        body  body      CreateTopicRequest  true  "Topic Payload"
// @Success      201  {object}  response.DefaultResponse{data=TopicResponse}
// @Failure      400  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      409  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /classes/{id}/materials/topics [post]
// @Security     BearerAuth
func (h *Handler) CreateTopic(c *gin.Context) {
	classID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req CreateTopicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format input tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.CreateTopic(ctx, classID, userID, userRole, req)
	if err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, "Topik berhasil ditambahkan", res)
}

// RenameTopic mengubah nama topik materi di kelas
// @Summary      Rename topic
// @Description  Rename topic for class materials
// @Tags         Materials
// @Accept       json
// @Produce      json
// @Param        id    path      string              true  "Class ID"
// @Param        body  body      RenameTopicRequest  true  "Rename Payload"
// @Success      200  {object}  response.DefaultResponse
// @Failure      400  {object}  response.DefaultResponse
// @Failure      401  {object}  response.DefaultResponse
// @Failure      403  {object}  response.DefaultResponse
// @Failure      500  {object}  response.DefaultResponse
// @Router       /classes/{id}/materials/topics/rename [put]
// @Security     BearerAuth
func (h *Handler) RenameTopic(c *gin.Context) {
	classID := c.Param("id")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	var req RenameTopicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Format input tidak valid", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.RenameTopic(ctx, classID, userID, userRole, req); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Nama topik berhasil diperbarui", nil)
}

// DeleteTopic menghapus topik materi (mereset ke topik default)
// @Summary      Delete topic
// @Description  Delete topic for class materials (resets to default topic)
// @Tags         Materials
// @Produce      json
// @Param        id     path      string  true  "Class ID"
// @Param        topic  query     string  true  "Topic name to delete"
// @Success      200    {object}  response.DefaultResponse
// @Failure      400    {object}  response.DefaultResponse
// @Failure      401    {object}  response.DefaultResponse
// @Failure      403    {object}  response.DefaultResponse
// @Failure      500    {object}  response.DefaultResponse
// @Router       /classes/{id}/materials/topics [delete]
// @Security     BearerAuth
func (h *Handler) DeleteTopic(c *gin.Context) {
	classID := c.Param("id")
	topic := c.Query("topic")
	userID := c.GetString(middleware.CtxUserID)
	userRole := UserRole(c.GetString(middleware.CtxRole))

	if topic == "" {
		response.Error(c, http.StatusBadRequest, "Parameter topic wajib diisi", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	if err := h.service.DeleteTopic(ctx, classID, topic, userID, userRole); err != nil {
		handleError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Topik materi berhasil dihapus", nil)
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
	case errors.Is(err, ErrUnauthorizedAccess), errors.Is(err, ErrMaterialForbidden), errors.Is(err, ErrMaterialCreateForbidden), errors.Is(err, ErrTeacherNotAssignedToClass):
		response.Error(c, http.StatusForbidden, err.Error(), nil)

	case errors.Is(err, ErrMaterialNotFound), errors.Is(err, ErrAcademicYearNotFound), errors.Is(err, ErrTopicNotFound):
		response.Error(c, http.StatusNotFound, err.Error(), nil)

	case errors.Is(err, ErrInvalidMaterialTitle), errors.Is(err, ErrDefaultTopicProtected), errors.Is(err, ErrInvalidTopicName):
		response.Error(c, http.StatusBadRequest, err.Error(), nil)

	case errors.Is(err, ErrTopicAlreadyExists):
		response.Error(c, http.StatusConflict, err.Error(), nil)

	default:
		slog.Error("Unhandled material module internal error", "error", err)
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
	}
}
