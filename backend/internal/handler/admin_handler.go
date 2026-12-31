package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"bps-attendance-backend/internal/middleware"
	"bps-attendance-backend/internal/model"
	"bps-attendance-backend/internal/service"
	"bps-attendance-backend/internal/utils"
)

type AdminHandler struct {
	adminService service.AdminService
}

func NewAdminHandler(adminService service.AdminService) *AdminHandler {
	return &AdminHandler{adminService: adminService}
}

func (h *AdminHandler) GetDashboardStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.adminService.GetDashboardStats(r.Context())
	if err != nil {
		log.Printf("[AdminHandler] GetDashboardStats error: %v", err)
		utils.ErrorResponse(w, http.StatusInternalServerError, "Gagal memuat statistik Super Admin", nil)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Statistik Super Admin berhasil dimuat", stats)
}

func (h *AdminHandler) GetAllAttendance(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	search := query.Get("search")
	dateStr := query.Get("date")
	startDate := query.Get("start_date")
	endDate := query.Get("end_date")
	status := query.Get("status")
	category := query.Get("category")

	page, _ := strconv.Atoi(query.Get("page"))
	if page <= 0 {
		page = 1
	}

	limit, _ := strconv.Atoi(query.Get("limit"))
	if limit <= 0 {
		limit = 50
	}

	res, err := h.adminService.GetAllAttendance(r.Context(), search, dateStr, startDate, endDate, status, category, page, limit)
	if err != nil {
		log.Printf("[AdminHandler] GetAllAttendance error: %v", err)
		utils.ErrorResponse(w, http.StatusInternalServerError, "Gagal memuat data presensi", nil)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Data presensi berhasil dimuat", res)
}

func (h *AdminHandler) GetAttendanceDetail(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	attID, err := uuid.Parse(idStr)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "ID presensi tidak valid", nil)
		return
	}

	res, err := h.adminService.GetAttendanceDetail(r.Context(), attID)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, err.Error(), nil)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Detail presensi berhasil dimuat", res)
}

func (h *AdminHandler) CreateAttendance(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req model.AdminCreateAttendanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Format payload tidak valid", nil)
		return
	}

	created, err := h.adminService.CreateAttendance(r.Context(), &req)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SuccessResponse(w, http.StatusCreated, "Data presensi berhasil ditambahkan oleh Super Admin", created)
}

func (h *AdminHandler) UpdateAttendance(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	attID, err := uuid.Parse(idStr)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "ID presensi tidak valid", nil)
		return
	}

	adminID, _ := middleware.GetAuthUserID(r.Context())

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req model.AdminUpdateAttendanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Format payload tidak valid", nil)
		return
	}

	updated, err := h.adminService.UpdateAttendance(r.Context(), attID, adminID, &req)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Data presensi berhasil diperbarui oleh Super Admin", updated)
}

func (h *AdminHandler) DeleteAttendance(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	attID, err := uuid.Parse(idStr)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "ID presensi tidak valid", nil)
		return
	}

	if err := h.adminService.DeleteAttendance(r.Context(), attID); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Data presensi berhasil dihapus", nil)
}

func (h *AdminHandler) GetUsersList(w http.ResponseWriter, r *http.Request) {
	list, err := h.adminService.GetUsersList(r.Context())
	if err != nil {
		log.Printf("[AdminHandler] GetUsersList error: %v", err)
		utils.ErrorResponse(w, http.StatusInternalServerError, "Gagal memuat daftar pengguna", nil)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Daftar pengguna berhasil dimuat", list)
}

func (h *AdminHandler) ListInterns(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	list, err := h.adminService.ListInterns(r.Context(), status)
	if err != nil {
		log.Printf("[AdminHandler] ListInterns error: %v", err)
		utils.ErrorResponse(w, http.StatusInternalServerError, "Gagal memuat daftar peserta magang", nil)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Daftar peserta magang berhasil dimuat", list)
}

func (h *AdminHandler) CreateIntern(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req model.AdminCreateInternRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Format payload peserta magang tidak valid", nil)
		return
	}

	created, err := h.adminService.CreateIntern(r.Context(), &req)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SuccessResponse(w, http.StatusCreated, "Data peserta magang berhasil ditambahkan", created)
}

func (h *AdminHandler) UpdateIntern(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	internID, err := uuid.Parse(idStr)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "ID peserta magang tidak valid", nil)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req model.AdminUpdateInternRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Format payload peserta magang tidak valid", nil)
		return
	}

	updated, err := h.adminService.UpdateIntern(r.Context(), internID, &req)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Data peserta magang berhasil diperbarui", updated)
}
