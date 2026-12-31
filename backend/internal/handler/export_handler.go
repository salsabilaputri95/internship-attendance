package handler

import (
	"encoding/csv"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"bps-attendance-backend/internal/repository"
	"bps-attendance-backend/internal/utils"
)

type ExportHandler struct {
	exportRepo repository.ExportRepository
}

func NewExportHandler(exportRepo repository.ExportRepository) *ExportHandler {
	return &ExportHandler{exportRepo: exportRepo}
}

// sanitizeCSVCell mitigates CSV formula injection when opened in spreadsheet apps.
func sanitizeCSVCell(s string) string {
	trimmed := strings.TrimLeft(s, " ")
	if trimmed == "" {
		return s
	}
	switch trimmed[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}

// ExportCSV streams a CSV download of attendance records for a date range.
// Query params: start_date (YYYY-MM-DD), end_date (YYYY-MM-DD), intern_id (optional UUID)
func (h *ExportHandler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	startDate := r.URL.Query().Get("start_date")
	endDate := r.URL.Query().Get("end_date")
	internIDParam := strings.TrimSpace(r.URL.Query().Get("intern_id"))

	witaLoc := time.FixedZone("WITA", 8*3600)
	nowWITA := time.Now().In(witaLoc)

	// Default to current month (WITA) if not provided
	if startDate == "" {
		startDate = fmt.Sprintf("%d-%02d-01", nowWITA.Year(), nowWITA.Month())
	}
	if endDate == "" {
		endDate = nowWITA.Format("2006-01-02")
	}

	// Validate date format
	if _, err := time.Parse("2006-01-02", startDate); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Format start_date tidak valid (gunakan YYYY-MM-DD)", nil)
		return
	}
	if _, err := time.Parse("2006-01-02", endDate); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Format end_date tidak valid (gunakan YYYY-MM-DD)", nil)
		return
	}

	var internIDPtr *string
	if internIDParam != "" {
		if _, err := uuid.Parse(internIDParam); err != nil {
			utils.ErrorResponse(w, http.StatusBadRequest, "Format intern_id tidak valid (harus UUID)", nil)
			return
		}
		internIDPtr = &internIDParam
	}

	rows, err := h.exportRepo.GetExportData(r.Context(), internIDPtr, startDate, endDate)
	if err != nil {
		log.Printf("[ExportHandler] ExportCSV error: %v", err)
		utils.ErrorResponse(w, http.StatusInternalServerError, "Gagal mengambil data untuk export laporan", nil)
		return
	}

	filename := fmt.Sprintf("presensi-magang-bps-jeneponto_%s_sd_%s.csv", startDate, endDate)

	// Stream CSV response
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")

	// Write UTF-8 BOM for Excel compatibility
	_, _ = w.Write([]byte("\xEF\xBB\xBF"))

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// CSV Header row
	_ = writer.Write([]string{
		"Nama Peserta",
		"Universitas",
		"Jurusan / Program Studi",
		"Tanggal",
		"Status Kehadiran",
		"Jam Masuk (WITA)",
		"Jam Pulang (WITA)",
		"Jarak Masuk (meter)",
		"Jarak Pulang (meter)",
		"Catatan",
	})

	for _, row := range rows {
		checkInStr := ""
		if row.CheckIn != nil {
			checkInStr = row.CheckIn.In(witaLoc).Format("15:04:05")
		}

		checkOutStr := ""
		if row.CheckOut != nil {
			checkOutStr = row.CheckOut.In(witaLoc).Format("15:04:05")
		}

		checkInDistStr := ""
		if row.CheckInDistance != nil {
			checkInDistStr = fmt.Sprintf("%.1f", *row.CheckInDistance)
		}

		checkOutDistStr := ""
		if row.CheckOutDistance != nil {
			checkOutDistStr = fmt.Sprintf("%.1f", *row.CheckOutDistance)
		}

		notesStr := ""
		if row.Notes != nil {
			notesStr = strings.TrimSpace(*row.Notes)
		}

		_ = writer.Write([]string{
			sanitizeCSVCell(row.InternName),
			sanitizeCSVCell(row.InternUniversity),
			sanitizeCSVCell(row.InternMajor),
			row.AttendanceDate,
			string(row.Status),
			checkInStr,
			checkOutStr,
			checkInDistStr,
			checkOutDistStr,
			sanitizeCSVCell(notesStr),
		})
	}
}
