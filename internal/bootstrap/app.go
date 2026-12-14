package bootstrap

import (
	"database/sql"
	"log/slog"
	"os"
	"strings"
	"time"

	"backend-lingualoop/config"
	_ "backend-lingualoop/docs"
	"backend-lingualoop/internal/middleware"
	"backend-lingualoop/internal/modules/academic_year"
	"backend-lingualoop/internal/modules/announcement"
	"backend-lingualoop/internal/modules/assignment"
	"backend-lingualoop/internal/modules/attendance"
	"backend-lingualoop/internal/modules/auth"
	"backend-lingualoop/internal/modules/class"
	"backend-lingualoop/internal/modules/dashboard"
	"backend-lingualoop/internal/modules/major"
	"backend-lingualoop/internal/modules/material"
	"backend-lingualoop/internal/modules/gradebook"
	"backend-lingualoop/internal/modules/notification"
	"backend-lingualoop/internal/modules/question_bank"
	"backend-lingualoop/internal/modules/student"
	"backend-lingualoop/internal/modules/student_portal"
	"backend-lingualoop/internal/modules/subject"
	"backend-lingualoop/internal/modules/teacher"
	"backend-lingualoop/internal/modules/region"
	"backend-lingualoop/internal/modules/file"
	"backend-lingualoop/internal/modules/schedule"
	"backend-lingualoop/internal/modules/settings"
	"backend-lingualoop/internal/modules/teacher_portal"
	"backend-lingualoop/pkg/jwt"
	"backend-lingualoop/pkg/storage"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupApp(db *sql.DB, isProduction bool) *gin.Engine {
	// 1. Set mode framework
	if isProduction {
		gin.SetMode(gin.ReleaseMode)
	}

	// 2. Inisialisasi router & trusted proxies
	router := gin.Default()
	trustedProxies := parseTrustedProxies(os.Getenv("TRUSTED_PROXIES"))
	if err := router.SetTrustedProxies(trustedProxies); err != nil {
		slog.Warn("Gagal mengkonfigurasi trusted proxies", "error", err)
	}

	// 3. Pasang Global Middleware (seperti CORS)
	router.Use(middleware.CORS())

	// Static Route untuk file publik
	router.Static("/uploads/public", "./uploads/public")

	// 4. Setup API Grouping, Versioning & Global Rate Limit
	apiLimiter := middleware.NewRateLimiter(120, time.Minute)
	api := router.Group("/api")
	v1 := api.Group("/v1")
	v1.Use(apiLimiter.Middleware())
	{
		// Registrasi Modul Fitur untuk V1
		cfg := config.GetConfig()
		jwtManager := jwt.NewManager(cfg.JWT.Secret, cfg.JWT.ExpirationHours)

		// Setup Storage
		var store storage.Storage
		if cfg.Storage.Driver == "supabase" {
			if cfg.Storage.SupabaseURL != "" && cfg.Storage.SupabaseSecretKey != "" && cfg.Storage.SupabaseBucket != "" {
				store = storage.NewSupabaseStorage(cfg.Storage.SupabaseURL, cfg.Storage.SupabaseSecretKey, cfg.Storage.SupabaseBucket)
				slog.Info("Storage driver initialized", "driver", "supabase", "bucket", cfg.Storage.SupabaseBucket)
			} else {
				slog.Warn("STORAGE_DRIVER=supabase tapi SUPABASE_URL/SUPABASE_SERVICE_KEY/SUPABASE_BUCKET belum lengkap, fallback ke local storage")
			}
		}
		if store == nil {
			baseURL := cfg.App.BaseURL
			if strings.TrimSpace(os.Getenv("APP_BASE_URL")) == "" {
				if railwayDomain := strings.TrimSpace(os.Getenv("RAILWAY_PUBLIC_DOMAIN")); railwayDomain != "" {
					baseURL = "https://" + strings.TrimPrefix(strings.TrimPrefix(railwayDomain, "https://"), "http://")
				}
			}
			store = storage.NewLocalStorage("./uploads", baseURL+"/uploads")
		}

		// Register Public Route
		auth.RegisterRoute(v1, db, jwtManager)

		// Register Protected Admin Routes
		adminProtected := v1.Group("")
		adminProtected.Use(middleware.RequireAuth(jwtManager, db))
		adminProtected.Use(middleware.RequireRole("admin"))

		file.RegisterRoute(adminProtected, db, store)
		major.RegisterRoute(adminProtected, db, store)
		teacher.RegisterRoute(adminProtected, db)
		student.RegisterRoute(adminProtected, db)
		class.RegisterRoute(adminProtected, db)
		subject.RegisterRoute(adminProtected, db)
		schedule.RegisterRoute(adminProtected, db)
		academic_year.RegisterRoute(adminProtected, db)
		dashboard.RegisterRoute(adminProtected, db)
		settings.RegisterRoute(adminProtected, db, store)

		// Register Protected Teacher Routes
		teacherProtected := v1.Group("/teacher-portal")
		teacherProtected.Use(middleware.RequireAuth(jwtManager, db))
		teacherProtected.Use(middleware.RequireRole("teacher"))

		teacher_portal.RegisterRoute(teacherProtected, db, store)

		// Register Protected Teacher Attendance Management Routes
		teacherAttendance := v1.Group("")
		teacherAttendance.Use(middleware.RequireAuth(jwtManager, db))
		teacherAttendance.Use(middleware.RequireRole("teacher", "admin"))
		attendance.RegisterTeacherRoute(teacherAttendance, db)

		// Register Protected Student Portal Routes
		studentProtected := v1.Group("/student-portal")
		studentProtected.Use(middleware.RequireAuth(jwtManager, db))
		studentProtected.Use(middleware.RequireRole("student"))

		student_portal.RegisterRoute(studentProtected, db)

		// Register Student-specific Feature Routes (Attendance & Notifications)
		studentFeatures := v1.Group("")
		studentFeatures.Use(middleware.RequireAuth(jwtManager, db))
		studentFeatures.Use(middleware.RequireRole("student"))
		attendance.RegisterStudentRoute(studentFeatures, db)
		notification.RegisterRoute(studentFeatures, db)

		// Register Authenticated Routes (Shared for Teacher, Student & Admin)
		authenticated := v1.Group("")
		authenticated.Use(middleware.RequireAuth(jwtManager, db))
		region.RegisterRoute(authenticated, db)
		file.RegisterAuthenticatedRoute(authenticated, db, store)
		class.RegisterAuthenticatedRoute(authenticated, db)
		announcement.RegisterRoute(authenticated, db)
		material.RegisterRoute(authenticated, db)
		assignment.RegisterRoute(authenticated, db)
		gradebook.RegisterRoute(authenticated, db)
		question_bank.RegisterRoute(authenticated, db)
	}

	// 5. Mount Swagger UI (Hanya jika bukan production)
	if !isProduction {
		router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	return router
}

func parseTrustedProxies(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if strings.EqualFold(trimmed, "none") {
		return nil
	}
	if trimmed != "" {
		parts := strings.Split(trimmed, ",")
		proxies := make([]string, 0, len(parts))
		for _, p := range parts {
			if item := strings.TrimSpace(p); item != "" {
				proxies = append(proxies, item)
			}
		}
		if len(proxies) > 0 {
			return proxies
		}
	}
	return []string{"127.0.0.1/32", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"}
}
