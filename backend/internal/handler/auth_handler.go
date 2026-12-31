package handler

import (
	"encoding/json"
	"net/http"

	"bps-attendance-backend/internal/middleware"
	"bps-attendance-backend/internal/service"
	"bps-attendance-backend/internal/utils"
)

type AuthHandler struct {
	authService service.AuthService
	isProd      bool
}

func NewAuthHandler(authService service.AuthService, isProd bool) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		isProd:      isProd,
	}
}

func (h *AuthHandler) setAuthCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.AuthCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.isProd,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})
}

func (h *AuthHandler) clearAuthCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.AuthCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.isProd,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req service.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request payload", nil)
		return
	}

	res, err := h.authService.Login(r.Context(), &req)
	if err != nil {
		utils.ErrorResponse(w, http.StatusUnauthorized, err.Error(), nil)
		return
	}

	h.setAuthCookie(w, res.Token)
	utils.SuccessResponse(w, http.StatusOK, "Login berhasil", res)
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req service.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Format payload tidak valid", nil)
		return
	}

	res, err := h.authService.RegisterIntern(r.Context(), &req)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	h.setAuthCookie(w, res.Token)
	utils.SuccessResponse(w, http.StatusCreated, "Pendaftaran akun peserta magang berhasil", res)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	h.clearAuthCookie(w)
	utils.SuccessResponse(w, http.StatusOK, "Logout berhasil", nil)
}

func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req service.ForgotPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Format payload tidak valid", nil)
		return
	}

	if err := h.authService.ResetPassword(r.Context(), &req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Kata sandi Anda berhasil diperbarui. Silakan login kembali.", nil)
}

func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetAuthUserID(r.Context())
	if !ok {
		utils.ErrorResponse(w, http.StatusUnauthorized, "Sesi tidak valid", nil)
		return
	}

	profile, err := h.authService.GetMe(r.Context(), userID)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, err.Error(), nil)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Berhasil mengambil data profil", profile)
}
