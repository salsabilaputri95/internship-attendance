package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"bps-attendance-backend/internal/config"
	"bps-attendance-backend/internal/database"
	"bps-attendance-backend/internal/handler"
	"bps-attendance-backend/internal/middleware"
	"bps-attendance-backend/internal/model"
	"bps-attendance-backend/internal/repository"
	"bps-attendance-backend/internal/service"
	"bps-attendance-backend/internal/storage"
	"bps-attendance-backend/internal/utils"
)

func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(self), geolocation=(self), microphone=()")
		next.ServeHTTP(w, r)
	})
}

func main() {
	cfg := config.LoadConfig()

	// 1. Database Connection
	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		log.Fatalf("[Server] Failed to connect to PostgreSQL: %v", err)
	}
	defer db.Close()

	// Ensure Super Admin (only from env) and Schema Updates
	if err := db.EnsureSuperAdminAndSchema(context.Background(), cfg); err != nil {
		log.Printf("[Server] Warning initializing superadmin: %v", err)
	}

	// 2. Storage Service (Local Filesystem Adapter)
	storageService, err := storage.NewLocalStorageService(cfg.LocalStoragePath, cfg.AppBaseURL)
	if err != nil {
		log.Fatalf("[Server] Failed to initialize storage service: %v", err)
	}

	// 3. Repositories
	userRepo := repository.NewUserRepository(db)
	internRepo := repository.NewInternRepository(db)
	locRepo := repository.NewLocationRepository(db)
	attRepo := repository.NewAttendanceRepository(db)
	exportRepo := repository.NewExportRepository(db)
	adminRepo := repository.NewAdminRepository(db)

	// 4. Services
	authService := service.NewAuthService(userRepo, internRepo, cfg)
	attService := service.NewAttendanceService(attRepo, locRepo, internRepo, storageService, cfg)
	mentorService := service.NewMentorService(attRepo, locRepo, internRepo, userRepo)
	locService := service.NewLocationService(locRepo)
	adminService := service.NewAdminService(adminRepo, userRepo, internRepo, locRepo)

	// 5. Handlers
	authHandler := handler.NewAuthHandler(authService, strings.EqualFold(cfg.AppEnv, "production"))
	attHandler := handler.NewAttendanceHandler(attService)
	mentorHandler := handler.NewMentorHandler(mentorService)
	locHandler := handler.NewLocationHandler(locService)
	exportHandler := handler.NewExportHandler(exportRepo)
	adminHandler := handler.NewAdminHandler(adminService)

	// Rate Limiters
	loginLimiter := middleware.NewRateLimiter(10, time.Minute, cfg.TrustProxy)   // 10 login attempts per minute per IP
	uploadLimiter := middleware.NewRateLimiter(30, time.Minute, cfg.TrustProxy)  // 30 uploads per minute per IP

	// 6. Router Setup
	r := chi.NewRouter()

	// Global Middlewares
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(securityHeadersMiddleware)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Health Check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		dbStatus := "CONNECTED"
		if err := db.Ping(); err != nil {
			dbStatus = "DISCONNECTED"
		}

		utils.SuccessResponse(w, http.StatusOK, "BPS Jeneponto Attendance API is running healthy", map[string]string{
			"status":      "UP",
			"database":    dbStatus,
			"environment": cfg.AppEnv,
		})
	})

	// Serve single uploaded image safely (authenticated, prevents directory listing and path traversal)
	r.With(middleware.AuthMiddleware(cfg.JWTSecret)).Get("/uploads/{filename}", func(w http.ResponseWriter, r *http.Request) {
		rawName := chi.URLParam(r, "filename")
		cleanName := filepath.Base(rawName)
		if cleanName == "" || cleanName == "." || cleanName == ".." || cleanName != rawName || strings.ContainsAny(cleanName, `/\`) {
			utils.ErrorResponse(w, http.StatusBadRequest, "Nama file tidak valid", nil)
			return
		}

		fullPath := filepath.Join(cfg.LocalStoragePath, cleanName)
		info, err := os.Stat(fullPath)
		if err != nil || info.IsDir() {
			utils.ErrorResponse(w, http.StatusNotFound, "File tidak ditemukan", nil)
			return
		}

		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "private, max-age=3600")
		http.ServeFile(w, r, fullPath)
	})

	// API Routes Group
	r.Route("/api", func(api chi.Router) {
		// --- PUBLIC AUTH ROUTES (rate-limited) ---
		api.With(loginLimiter.Limit).Post("/auth/login", authHandler.Login)
		api.With(loginLimiter.Limit).Post("/auth/register", authHandler.Register)
		api.Post("/auth/logout", authHandler.Logout)
		api.With(loginLimiter.Limit).Post("/auth/forgot-password", authHandler.ForgotPassword)
		api.Get("/locations", locHandler.GetActiveLocation)

		// --- PROTECTED ROUTES ---
		api.Group(func(protected chi.Router) {
			protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))

			// User Profile
			protected.Get("/auth/me", authHandler.GetMe)
			protected.Get("/attendance/{id}", attHandler.GetByID)

			// Intern Attendance Routes (Role: intern or admin)
			protected.Group(func(internRoute chi.Router) {
				internRoute.Use(middleware.RequireRole(model.RoleIntern, model.RoleAdmin))

				// Rate-limit photo upload endpoints
				internRoute.With(uploadLimiter.Limit).Post("/attendance/check-in", attHandler.CheckIn)
				internRoute.With(uploadLimiter.Limit).Post("/attendance/check-out", attHandler.CheckOut)
				internRoute.Post("/attendance/leave", attHandler.SubmitLeave)
				internRoute.Get("/attendance/today", attHandler.GetToday)
				internRoute.Get("/attendance/history", attHandler.GetHistory)
			})

			// Mentor & Management Routes (Role: mentor or admin)
			protected.Group(func(mentorRoute chi.Router) {
				mentorRoute.Use(middleware.RequireRole(model.RoleMentor, model.RoleAdmin))

				mentorRoute.Get("/mentor/dashboard", mentorHandler.GetDashboard)
				mentorRoute.Get("/mentor/attendance", mentorHandler.GetAttendanceList)
				mentorRoute.Get("/mentor/attendance/{id}", mentorHandler.GetAttendanceDetail)
				mentorRoute.Post("/mentor/attendance/{id}/correct", mentorHandler.CorrectAttendance)
				mentorRoute.Get("/mentor/interns", mentorHandler.GetInterns)
				mentorRoute.Get("/mentor/interns/{id}/history", mentorHandler.GetInternAttendanceHistory)

				// Export Laporan (CSV)
				mentorRoute.Get("/export/csv", exportHandler.ExportCSV)

				// Location Management
				mentorRoute.Get("/locations/all", locHandler.GetAllLocations)
				mentorRoute.Put("/locations/{id}", locHandler.UpdateLocation)
			})

			// Super Admin Routes (Role: admin)
			protected.Group(func(adminRoute chi.Router) {
				adminRoute.Use(middleware.RequireRole(model.RoleAdmin))

				adminRoute.Get("/admin/dashboard-stats", adminHandler.GetDashboardStats)
				adminRoute.Get("/admin/attendance", adminHandler.GetAllAttendance)
				adminRoute.Get("/admin/attendance/{id}", adminHandler.GetAttendanceDetail)
				adminRoute.Post("/admin/attendance", adminHandler.CreateAttendance)
				adminRoute.Put("/admin/attendance/{id}", adminHandler.UpdateAttendance)
				adminRoute.Delete("/admin/attendance/{id}", adminHandler.DeleteAttendance)
				adminRoute.Get("/admin/users-list", adminHandler.GetUsersList)
				adminRoute.Get("/admin/interns", adminHandler.ListInterns)
				adminRoute.Post("/admin/interns", adminHandler.CreateIntern)
				adminRoute.Put("/admin/interns/{id}", adminHandler.UpdateIntern)
			})
		})
	})

	serverAddr := fmt.Sprintf(":%s", cfg.AppPort)
	srv := &http.Server{
		Addr:              serverAddr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("[Server] Starting BPS Jeneponto Backend REST API on port %s...", cfg.AppPort)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("[Server] Fatal error starting server: %v", err)
	}
}
