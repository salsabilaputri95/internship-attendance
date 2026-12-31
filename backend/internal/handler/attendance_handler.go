package handler

import (
	"encoding/json"
	"io"
	"math"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"bps-attendance-backend/internal/middleware"
	"bps-attendance-backend/internal/model"
	"bps-attendance-backend/internal/service"
	"bps-attendance-backend/internal/utils"
)

func validateCoordinates(lat, lon float64) bool {
	if math.IsNaN(lat) || math.IsInf(lat, 0) || lat < -90 || lat > 90 {
		return false
	}
	if math.IsNaN(lon) || math.IsInf(lon, 0) || lon < -180 || lon > 180 {
		return false
	}
	return true
}

type AttendanceHandler struct {
	attService service.AttendanceService
}

func NewAttendanceHandler(attService service.AttendanceService) *AttendanceHandler {
	return &AttendanceHandler{attService: attService}
}

func (h *AttendanceHandler) CheckIn(w http.ResponseWriter, r *http.Request) {
	internID, ok := middleware.GetAuthInternID(r.Context())
	if !ok || internID == nil {
		utils.ErrorResponse(w, http.StatusForbidden, "Akses hanya untuk akun peserta magang aktif", nil)
		return
	}

	// Limit request body size (5MB max) and parse multipart form
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Gagal memproses form-data atau ukuran melebihi batas 5MB", nil)
		return
	}

	latStr := r.FormValue("latitude")
	lonStr := r.FormValue("longitude")
	accStr := r.FormValue("accuracy")
	notes := r.FormValue("notes")

	latitude, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Koordinat latitude tidak valid", nil)
		return
	}

	longitude, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Koordinat longitude tidak valid", nil)
		return
	}

	if !validateCoordinates(latitude, longitude) {
		utils.ErrorResponse(w, http.StatusBadRequest, "Koordinat GPS berada di luar rentang yang valid", nil)
		return
	}

	accuracy, _ := strconv.ParseFloat(accStr, 64)

	// Photo file (optional / disabled requirement)
	var photoName, photoType string
	var photoSize int64
	var fileReader io.Reader

	file, fileHeader, err := r.FormFile("photo")
	if err == nil {
		defer file.Close()
		fileReader = file
		photoName = fileHeader.Filename
		photoType = fileHeader.Header.Get("Content-Type")
		photoSize = fileHeader.Size
	}

	req := &service.CheckInRequest{
		InternID:    *internID,
		Latitude:    latitude,
		Longitude:   longitude,
		Accuracy:    accuracy,
		Notes:       notes,
		PhotoReader: fileReader,
		PhotoName:   photoName,
		PhotoType:   photoType,
		PhotoSize:   photoSize,
	}

	att, err := h.attService.CheckIn(r.Context(), req)
	if err != nil {
		utils.ErrorResponse(w, http.StatusUnprocessableEntity, err.Error(), nil)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Absen masuk berhasil dicatat", att)
}

func (h *AttendanceHandler) CheckOut(w http.ResponseWriter, r *http.Request) {
	internID, ok := middleware.GetAuthInternID(r.Context())
	if !ok || internID == nil {
		utils.ErrorResponse(w, http.StatusForbidden, "Akses hanya untuk akun peserta magang aktif", nil)
		return
	}

	// Limit request body size (5MB max) and parse multipart form
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Gagal memproses form-data atau ukuran melebihi batas 5MB", nil)
		return
	}

	latStr := r.FormValue("latitude")
	lonStr := r.FormValue("longitude")
	accStr := r.FormValue("accuracy")
	notes := r.FormValue("notes")

	latitude, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Koordinat latitude tidak valid", nil)
		return
	}

	longitude, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Koordinat longitude tidak valid", nil)
		return
	}

	if !validateCoordinates(latitude, longitude) {
		utils.ErrorResponse(w, http.StatusBadRequest, "Koordinat GPS berada di luar rentang yang valid", nil)
		return
	}

	accuracy, _ := strconv.ParseFloat(accStr, 64)

	// Photo file (optional / disabled requirement)
	var photoName, photoType string
	var photoSize int64
	var fileReader io.Reader

	file, fileHeader, err := r.FormFile("photo")
	if err == nil {
		defer file.Close()
		fileReader = file
		photoName = fileHeader.Filename
		photoType = fileHeader.Header.Get("Content-Type")
		photoSize = fileHeader.Size
	}

	req := &service.CheckOutRequest{
		InternID:    *internID,
		Latitude:    latitude,
		Longitude:   longitude,
		Accuracy:    accuracy,
		Notes:       notes,
		PhotoReader: fileReader,
		PhotoName:   photoName,
		PhotoType:   photoType,
		PhotoSize:   photoSize,
	}

	att, err := h.attService.CheckOut(r.Context(), req)
	if err != nil {
		utils.ErrorResponse(w, http.StatusUnprocessableEntity, err.Error(), nil)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Absen pulang berhasil dicatat", att)
}

func (h *AttendanceHandler) SubmitLeave(w http.ResponseWriter, r *http.Request) {
	internID, ok := middleware.GetAuthInternID(r.Context())
	if !ok || internID == nil {
		utils.ErrorResponse(w, http.StatusForbidden, "Akses hanya untuk akun peserta magang", nil)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req service.LeaveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Format payload pengajuan izin tidak valid", nil)
		return
	}

	req.InternID = *internID
	att, err := h.attService.SubmitLeave(r.Context(), &req)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Pengajuan izin berhasil dicatat", att)
}

func (h *AttendanceHandler) GetToday(w http.ResponseWriter, r *http.Request) {
	internID, ok := middleware.GetAuthInternID(r.Context())
	if !ok || internID == nil {
		utils.ErrorResponse(w, http.StatusForbidden, "Akses hanya untuk akun peserta magang", nil)
		return
	}

	todayData, err := h.attService.GetToday(r.Context(), *internID)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Data kehadiran hari ini berhasil dimuat", todayData)
}

func (h *AttendanceHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	internID, ok := middleware.GetAuthInternID(r.Context())
	if !ok || internID == nil {
		utils.ErrorResponse(w, http.StatusForbidden, "Akses hanya untuk akun peserta magang", nil)
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	history, summary, err := h.attService.GetHistory(r.Context(), *internID, limit, offset)
	if err != nil {
		utils.ErrorResponse(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, "Riwayat kehadiran berhasil dimuat", map[string]interface{}{
		"history": history,
		"summary": summary,
	})
}

func (h *AttendanceHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.GetAuthClaims(r.Context())
	if !ok || claims == nil {
		utils.ErrorResponse(w, http.StatusUnauthorized, "Sesi tidak valid", nil)
		return
	}

	idParam := chi.URLParam(r, "id")
	attID, err := uuid.Parse(idParam)
	if err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "ID absensi tidak valid", nil)
		return
	}

	detail, err := h.attService.GetByID(r.Context(), attID)
	if err != nil {
		utils.ErrorResponse(w, http.StatusNotFound, err.Error(), nil)
		return
	}

	// Prevent IDOR/BOLA: interns may only read their own attendance records
	if claims.Role == model.RoleIntern {
		if claims.InternID == nil || detail.InternID == nil || *detail.InternID != *claims.InternID {
			utils.ErrorResponse(w, http.StatusForbidden, "Akses ditolak: Anda tidak memiliki wewenang melihat data absensi ini", nil)
			return
		}
	}

	utils.SuccessResponse(w, http.StatusOK, "Detail absensi berhasil dimuat", detail)
}
