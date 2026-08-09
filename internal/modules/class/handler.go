package class

import (
	"context"
	"errors"
	"net/http"
	"time"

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

// GetAll mengambil semua data kelas
// @Summary      Get all classes
// @Description  Get a list of all classes
// @Tags         Classes
// @Produce      json
// @Success      200 {object} response.DefaultResponse{data=[]ClassResponse}
// @Failure      500 {object} response.DefaultResponse
// @Router       /classes [get]
// @Security      BearerAuth
func (h *Handler) GetAll(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	classes, err := h.service.GetAll(ctx)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil data kelas", classes)
}

// GetByID mengambil data kelas berdasarkan ID
// @Summary      Get class by ID
// @Description  Get detailed information of a class by its ID
// @Tags         Classes
// @Produce      json
// @Param        id   path      string  true  "Class ID"
// @Success      200 {object} response.DefaultResponse{data=ClassResponse}
// @Failure      400 {object} response.DefaultResponse
// @Failure      404 {object} response.DefaultResponse
// @Failure      500 {object} response.DefaultResponse
// @Router       /classes/{id} [get]
// @Security      BearerAuth
func (h *Handler) GetByID(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.Error(c, http.StatusBadRequest, "ID kelas wajib diisi", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	class, err := h.service.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrClassNotFound) {
			response.Error(c, http.StatusNotFound, err.Error(), nil)
			return
		}
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil data kelas", class)
}

// Create menambahkan data kelas baru (Single)
// @Summary      Create new class
// @Description  Add a single new class to the system
// @Tags         Classes
// @Accept       json
// @Produce      json
// @Param        request body ClassRequest true "Class Data"
// @Success      201 {object} response.DefaultResponse{data=ClassResponse}
// @Failure      400 {object} response.DefaultResponse
// @Failure      409 {object} response.DefaultResponse
// @Failure      500 {object} response.DefaultResponse
// @Router       /classes [post]
// @Security      BearerAuth
func (h *Handler) Create(c *gin.Context) {
	var req ClassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.Create(ctx, req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if errors.Is(err, ErrClassNameExists) {
			statusCode = http.StatusConflict
		} else if errors.Is(err, ErrMajorRequired) {
			statusCode = http.StatusBadRequest
		}
		response.Error(c, statusCode, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusCreated, "Berhasil menambahkan kelas baru", res)
}

// CreateBatch membuat banyak kelas otomatis (Generative Alphabet)
// @Summary      Create classes in batch
// @Description  Auto-generate multiple classes alphabetically per level based on existing DB records
// @Tags         Classes
// @Accept       json
// @Produce      json
// @Param        request body ClassBatchRequest true "Batch Class Data"
// @Success      201 {object} response.DefaultResponse{data=[]ClassResponse}
// @Failure      400 {object} response.DefaultResponse
// @Failure      500 {object} response.DefaultResponse
// @Router       /classes/batch [post]
// @Security      BearerAuth
func (h *Handler) CreateBatch(c *gin.Context) {
	var req ClassBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second) // Batch butuh waktu lebih
	defer cancel()

	res, err := h.service.CreateBatch(ctx, req)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusCreated, "Berhasil membuat kelas secara massal", res)
}

// Update merubah data kelas (kuota / wali kelas)
// @Summary      Update class
// @Description  Update existing class capacity or homeroom teacher
// @Tags         Classes
// @Accept       json
// @Produce      json
// @Param        id      path     string             true  "Class ID"
// @Param        request body     ClassUpdateRequest true  "Class Data"
// @Success      200 {object} response.DefaultResponse{data=ClassResponse}
// @Failure      400 {object} response.DefaultResponse
// @Failure      404 {object} response.DefaultResponse
// @Failure      500 {object} response.DefaultResponse
// @Router       /classes/{id} [put]
// @Security      BearerAuth
func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.Error(c, http.StatusBadRequest, "ID kelas wajib diisi", nil)
		return
	}

	var req ClassUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	res, err := h.service.Update(ctx, id, req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if errors.Is(err, ErrClassNotFound) {
			statusCode = http.StatusNotFound
		}
		response.Error(c, statusCode, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil memperbarui data kelas", res)
}

// Delete menghapus data kelas secara soft delete
// @Summary      Delete class
// @Description  Soft delete a class by ID
// @Tags         Classes
// @Produce      json
// @Param        id   path      string  true  "Class ID"
// @Success      200 {object} response.DefaultResponse
// @Failure      400 {object} response.DefaultResponse
// @Failure      404 {object} response.DefaultResponse
// @Failure      500 {object} response.DefaultResponse
// @Router       /classes/{id} [delete]
// @Security      BearerAuth
func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.Error(c, http.StatusBadRequest, "ID kelas wajib diisi", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	err := h.service.Delete(ctx, id)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if errors.Is(err, ErrClassNotFound) {
			statusCode = http.StatusNotFound
		}
		response.Error(c, statusCode, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil menghapus data kelas", nil)
}

// ==========================================
// Teacher Subject Class (TSC) Handlers
// ==========================================

// GetTeacherSubjectsInClass mengambil daftar guru & mapel dalam satu kelas
// @Summary      Get teacher-subject assignments in a class
// @Description  Get a list of teacher-subject assignments for a specific class
// @Tags         Classes
// @Produce      json
// @Param        id   path      string  true  "Class ID"
// @Success      200 {object} response.DefaultResponse{data=[]TeacherSubjectClassResponse}
// @Failure      400 {object} response.DefaultResponse
// @Failure      500 {object} response.DefaultResponse
// @Router       /classes/{id}/teacher-subjects [get]
// @Security     BearerAuth
func (h *Handler) GetTeacherSubjectsInClass(c *gin.Context) {
	classID := c.Param("id")
	if classID == "" {
		response.Error(c, http.StatusBadRequest, "ID kelas wajib diisi", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	results, err := h.service.GetTeacherSubjectsInClass(ctx, classID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil daftar guru-mapel kelas", results)
}

// AssignTeacherSubject menugaskan guru untuk mengajar mapel di kelas
// @Summary      Assign teacher to subject in class
// @Description  Create a new teacher-subject-class assignment
// @Tags         Classes
// @Accept       json
// @Produce      json
// @Param        id      path     string                       true  "Class ID"
// @Param        request body     AssignTeacherSubjectRequest   true  "Assignment Data"
// @Success      201 {object} response.DefaultResponse{data=TeacherSubjectClassResponse}
// @Failure      400 {object} response.DefaultResponse
// @Failure      409 {object} response.DefaultResponse
// @Failure      500 {object} response.DefaultResponse
// @Router       /classes/{id}/teacher-subjects [post]
// @Security     BearerAuth
func (h *Handler) AssignTeacherSubject(c *gin.Context) {
	classID := c.Param("id")
	if classID == "" {
		response.Error(c, http.StatusBadRequest, "ID kelas wajib diisi", nil)
		return
	}

	var req AssignTeacherSubjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	result, err := h.service.AssignTeacherSubject(ctx, classID, req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if errors.Is(err, ErrTSCDuplicate) {
			statusCode = http.StatusConflict
		}
		response.Error(c, statusCode, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusCreated, "Berhasil menugaskan guru-mapel ke kelas", result)
}

// RemoveTeacherSubject menghapus penugasan guru-mapel dari kelas
// @Summary      Remove teacher-subject assignment
// @Description  Soft delete a teacher-subject-class assignment
// @Tags         Classes
// @Produce      json
// @Param        id    path      string  true  "Class ID"
// @Param        tscId path      string  true  "Assignment ID"
// @Success      200 {object} response.DefaultResponse
// @Failure      400 {object} response.DefaultResponse
// @Failure      404 {object} response.DefaultResponse
// @Failure      500 {object} response.DefaultResponse
// @Router       /classes/{id}/teacher-subjects/{tscId} [delete]
// @Security     BearerAuth
func (h *Handler) RemoveTeacherSubject(c *gin.Context) {
	tscID := c.Param("tscId")
	if tscID == "" {
		response.Error(c, http.StatusBadRequest, "ID penugasan wajib diisi", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	err := h.service.RemoveTeacherSubject(ctx, tscID)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if errors.Is(err, ErrTSCNotFound) {
			statusCode = http.StatusNotFound
		}
		response.Error(c, statusCode, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil menghapus penugasan guru-mapel", nil)
}

// ==========================================
// Student Class Handlers
// ==========================================

func (h *Handler) GetStudentsInClass(c *gin.Context) {
	classID := c.Param("id")
	if classID == "" {
		response.Error(c, http.StatusBadRequest, "ID kelas wajib diisi", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	results, err := h.service.GetStudentsInClass(ctx, classID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil daftar siswa kelas", results)
}

func (h *Handler) AddStudentToClass(c *gin.Context) {
	classID := c.Param("id")
	if classID == "" {
		response.Error(c, http.StatusBadRequest, "ID kelas wajib diisi", nil)
		return
	}

	var req AddStudentToClassRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	result, err := h.service.AddStudentToClass(ctx, classID, req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if errors.Is(err, ErrStudentAlreadyInClass) {
			statusCode = http.StatusConflict
		}
		response.Error(c, statusCode, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusCreated, "Berhasil menambahkan siswa ke kelas", result)
}

func (h *Handler) RemoveStudentFromClass(c *gin.Context) {
	classID := c.Param("id")
	studentID := c.Param("studentId")
	if classID == "" || studentID == "" {
		response.Error(c, http.StatusBadRequest, "ID kelas dan ID siswa wajib diisi", nil)
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	err := h.service.RemoveStudentFromClass(ctx, classID, studentID)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if errors.Is(err, ErrStudentClassNotFound) {
			statusCode = http.StatusNotFound
		}
		response.Error(c, statusCode, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengeluarkan siswa dari kelas", nil)
}

func (h *Handler) GetStudentCounts(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	counts, err := h.service.GetStudentCounts(ctx)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	response.Success(c, http.StatusOK, "Berhasil mengambil jumlah siswa per kelas", counts)
}

