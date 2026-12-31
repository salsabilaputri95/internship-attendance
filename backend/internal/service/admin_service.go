package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"bps-attendance-backend/internal/model"
	"bps-attendance-backend/internal/repository"
)

type AdminService interface {
	GetDashboardStats(ctx context.Context) (*model.AdminDashboardStats, error)
	GetAllAttendance(ctx context.Context, search, dateStr, startDate, endDate, status, category string, page, limit int) (map[string]interface{}, error)
	GetAttendanceDetail(ctx context.Context, id uuid.UUID) (map[string]interface{}, error)
	CreateAttendance(ctx context.Context, req *model.AdminCreateAttendanceRequest) (*model.AdminAttendanceItem, error)
	UpdateAttendance(ctx context.Context, id uuid.UUID, adminID uuid.UUID, req *model.AdminUpdateAttendanceRequest) (*model.AdminAttendanceItem, error)
	DeleteAttendance(ctx context.Context, id uuid.UUID) error
	GetUsersList(ctx context.Context) ([]model.AdminUserListItem, error)
	ListInterns(ctx context.Context, status string) ([]model.InternWithUser, error)
	CreateIntern(ctx context.Context, req *model.AdminCreateInternRequest) (*model.InternWithUser, error)
	UpdateIntern(ctx context.Context, internID uuid.UUID, req *model.AdminUpdateInternRequest) (*model.InternWithUser, error)
}

type adminService struct {
	adminRepo  repository.AdminRepository
	userRepo   repository.UserRepository
	internRepo repository.InternRepository
	locRepo    repository.LocationRepository
}

func NewAdminService(adminRepo repository.AdminRepository, userRepo repository.UserRepository, internRepo repository.InternRepository, locRepo repository.LocationRepository) AdminService {
	return &adminService{
		adminRepo:  adminRepo,
		userRepo:   userRepo,
		internRepo: internRepo,
		locRepo:    locRepo,
	}
}

func (s *adminService) GetDashboardStats(ctx context.Context) (*model.AdminDashboardStats, error) {
	return s.adminRepo.GetDashboardStats(ctx)
}

func (s *adminService) GetAllAttendance(ctx context.Context, search, dateStr, startDate, endDate, status, category string, page, limit int) (map[string]interface{}, error) {
	if limit <= 0 {
		limit = 50
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	items, totalRows, err := s.adminRepo.GetAllAttendance(ctx, search, dateStr, startDate, endDate, status, category, limit, offset)
	if err != nil {
		return nil, err
	}

	totalPages := (totalRows + limit - 1) / limit
	if totalPages == 0 {
		totalPages = 1
	}

	return map[string]interface{}{
		"items":        items,
		"total_rows":   totalRows,
		"page":         page,
		"limit":        limit,
		"total_pages":  totalPages,
	}, nil
}

func (s *adminService) GetAttendanceDetail(ctx context.Context, id uuid.UUID) (map[string]interface{}, error) {
	att, err := s.adminRepo.GetAttendanceByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if att == nil {
		return nil, errors.New("data absensi tidak ditemukan")
	}

	corrections, _ := s.adminRepo.GetCorrectionsByAttendanceID(ctx, id)

	return map[string]interface{}{
		"attendance":  att,
		"corrections": corrections,
	}, nil
}

func (s *adminService) CreateAttendance(ctx context.Context, req *model.AdminCreateAttendanceRequest) (*model.AdminAttendanceItem, error) {
	if req.UserID == uuid.Nil {
		return nil, errors.New("pengguna (user_id) wajib dipilih")
	}
	reqDate := strings.TrimSpace(req.AttendanceDate)
	if reqDate == "" {
		return nil, errors.New("tanggal absensi wajib diisi")
	}
	if _, err := time.Parse("2006-01-02", reqDate); err != nil {
		return nil, errors.New("format tanggal absensi tidak valid (gunakan YYYY-MM-DD)")
	}
	req.AttendanceDate = reqDate

	if req.DistanceIn != nil && *req.DistanceIn < 0 {
		return nil, errors.New("jarak masuk tidak boleh bernilai negatif")
	}
	if req.DistanceOut != nil && *req.DistanceOut < 0 {
		return nil, errors.New("jarak pulang tidak boleh bernilai negatif")
	}

	// Validate status
	statusUpper := strings.ToUpper(strings.TrimSpace(req.Status))
	if statusUpper == "" {
		statusUpper = string(model.StatusHadir)
	}
	validStatuses := map[string]bool{
		string(model.StatusHadir):      true,
		string(model.StatusTerlambat):  true,
		string(model.StatusIzin):       true,
		string(model.StatusSakit):      true,
		string(model.StatusAlpha):      true,
		string(model.StatusBelumHadir): true,
	}
	if !validStatuses[statusUpper] {
		return nil, fmt.Errorf("status '%s' tidak valid. Gunakan HADIR, TERLAMBAT, IZIN, SAKIT, atau ALPHA", req.Status)
	}

	// Default office location coordinates
	defaultLat := -5.6783321
	defaultLng := 119.7498101
	defaultAcc := 10.0
	loc, _ := s.locRepo.GetActiveLocation(ctx)
	if loc != nil {
		defaultLat = loc.Latitude
		defaultLng = loc.Longitude
	}

	var checkInTime *time.Time
	if req.CheckInTime != nil && strings.TrimSpace(*req.CheckInTime) != "" {
		t, err := parseTimeWithDate(req.AttendanceDate, *req.CheckInTime)
		if err == nil {
			checkInTime = &t
		}
	}

	var checkOutTime *time.Time
	if req.CheckOutTime != nil && strings.TrimSpace(*req.CheckOutTime) != "" {
		t, err := parseTimeWithDate(req.AttendanceDate, *req.CheckOutTime)
		if err == nil {
			checkOutTime = &t
		}
	}

	var checkInLatPtr, checkInLngPtr, checkInAccPtr, distInPtr *float64
	var checkOutLatPtr, checkOutLngPtr, checkOutAccPtr, distOutPtr *float64

	isLeaveOrAlpha := statusUpper == "IZIN" || statusUpper == "SAKIT" || statusUpper == "ALPHA"

	if req.DistanceIn != nil {
		distInPtr = req.DistanceIn
		checkInLatPtr = &defaultLat
		checkInLngPtr = &defaultLng
		checkInAccPtr = &defaultAcc
	} else if !isLeaveOrAlpha && checkInTime != nil {
		defaultDistIn := 5.0
		distInPtr = &defaultDistIn
		checkInLatPtr = &defaultLat
		checkInLngPtr = &defaultLng
		checkInAccPtr = &defaultAcc
	}

	if req.DistanceOut != nil {
		distOutPtr = req.DistanceOut
		checkOutLatPtr = &defaultLat
		checkOutLngPtr = &defaultLng
		checkOutAccPtr = &defaultAcc
	} else if !isLeaveOrAlpha && checkOutTime != nil {
		defaultDistOut := 5.0
		distOutPtr = &defaultDistOut
		checkOutLatPtr = &defaultLat
		checkOutLngPtr = &defaultLng
		checkOutAccPtr = &defaultAcc
	}

	var notesPtr *string
	if req.Notes != nil && strings.TrimSpace(*req.Notes) != "" {
		cleaned := strings.TrimSpace(*req.Notes)
		notesPtr = &cleaned
	}

	newAtt := model.Attendance{
		ID:                 uuid.New(),
		UserID:             &req.UserID,
		AttendanceDate:     req.AttendanceDate,
		CheckIn:            checkInTime,
		CheckInLatitude:    checkInLatPtr,
		CheckInLongitude:   checkInLngPtr,
		CheckInAccuracy:    checkInAccPtr,
		CheckInDistance:    distInPtr,
		CheckOut:           checkOutTime,
		CheckOutLatitude:   checkOutLatPtr,
		CheckOutLongitude:  checkOutLngPtr,
		CheckOutAccuracy:   checkOutAccPtr,
		CheckOutDistance:   distOutPtr,
		Status:             model.AttendanceStatus(statusUpper),
		Notes:              notesPtr,
	}

	if err := s.adminRepo.CreateAttendance(ctx, &newAtt); err != nil {
		if strings.Contains(err.Error(), "uq_intern_attendance_date") || strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
			return nil, errors.New("data presensi untuk pengguna pada tanggal tersebut sudah ada")
		}
		return nil, err
	}

	return s.adminRepo.GetAttendanceByID(ctx, newAtt.ID)
}

func (s *adminService) UpdateAttendance(ctx context.Context, id uuid.UUID, adminID uuid.UUID, req *model.AdminUpdateAttendanceRequest) (*model.AdminAttendanceItem, error) {
	existing, err := s.adminRepo.GetAttendanceByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("data absensi tidak ditemukan")
	}

	if req.DistanceIn != nil && *req.DistanceIn < 0 {
		return nil, errors.New("jarak masuk tidak boleh bernilai negatif")
	}
	if req.DistanceOut != nil && *req.DistanceOut < 0 {
		return nil, errors.New("jarak pulang tidak boleh bernilai negatif")
	}

	// Capture old value for audit trail
	oldVal := map[string]interface{}{
		"status":             existing.Status,
		"attendance_date":    existing.AttendanceDate,
		"check_in":           existing.CheckIn,
		"check_out":          existing.CheckOut,
		"check_in_distance":  existing.CheckInDistance,
		"check_out_distance": existing.CheckOutDistance,
		"notes":              existing.Notes,
	}

	targetDate := existing.AttendanceDate
	if req.AttendanceDate != nil && strings.TrimSpace(*req.AttendanceDate) != "" {
		parsedDate := strings.TrimSpace(*req.AttendanceDate)
		if _, err := time.Parse("2006-01-02", parsedDate); err != nil {
			return nil, errors.New("format tanggal absensi tidak valid (gunakan YYYY-MM-DD)")
		}
		targetDate = parsedDate
	}

	checkInTime := existing.CheckIn
	if req.CheckInTime != nil {
		if strings.TrimSpace(*req.CheckInTime) == "" {
			checkInTime = nil
		} else {
			t, err := parseTimeWithDate(targetDate, *req.CheckInTime)
			if err == nil {
				checkInTime = &t
			}
		}
	}

	statusUpper := strings.ToUpper(strings.TrimSpace(req.Status))
	if statusUpper == "" || statusUpper == "HADIR" || statusUpper == "TERLAMBAT" {
		if checkInTime != nil {
			witaLoc := time.FixedZone("WITA", 8*3600)
			cinWITA := checkInTime.In(witaLoc)
			if cinWITA.Hour() < 7 || (cinWITA.Hour() == 7 && cinWITA.Minute() <= 30) {
				statusUpper = "HADIR"
			} else {
				statusUpper = "TERLAMBAT"
			}
		} else if statusUpper == "" {
			statusUpper = "ALPHA"
		}
	}

	checkOutTime := existing.CheckOut
	if req.CheckOutTime != nil {
		if strings.TrimSpace(*req.CheckOutTime) == "" {
			checkOutTime = nil
		} else {
			t, err := parseTimeWithDate(targetDate, *req.CheckOutTime)
			if err == nil {
				checkOutTime = &t
			}
		}
	}

	distIn := existing.CheckInDistance
	if req.DistanceIn != nil {
		distIn = req.DistanceIn
	}

	distOut := existing.CheckOutDistance
	if req.DistanceOut != nil {
		distOut = req.DistanceOut
	}

	var notes *string
	if req.Notes != nil {
		if strings.TrimSpace(*req.Notes) != "" {
			cleanNotes := strings.TrimSpace(*req.Notes)
			notes = &cleanNotes
		} else {
			notes = nil // Explicitly delete/set to NULL in database
		}
	} else {
		notes = existing.Notes
	}

	updatedAtt := model.Attendance{
		ID:               id,
		AttendanceDate:   targetDate,
		CheckIn:          checkInTime,
		CheckInDistance:  distIn,
		CheckOut:         checkOutTime,
		CheckOutDistance: distOut,
		Status:           model.AttendanceStatus(statusUpper),
		Notes:            notes,
	}

	if err := s.adminRepo.UpdateAttendance(ctx, &updatedAtt); err != nil {
		return nil, err
	}

	// Record audit correction log
	newVal := map[string]interface{}{
		"status":             updatedAtt.Status,
		"attendance_date":    updatedAtt.AttendanceDate,
		"check_in":           updatedAtt.CheckIn,
		"check_out":          updatedAtt.CheckOut,
		"check_in_distance":  updatedAtt.CheckInDistance,
		"check_out_distance": updatedAtt.CheckOutDistance,
		"notes":              updatedAtt.Notes,
	}

	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "Diperbarui oleh Super Admin"
	}

	oldJSON, _ := json.Marshal(oldVal)
	newJSON, _ := json.Marshal(newVal)

	corr := model.AttendanceCorrection{
		ID:           uuid.New(),
		AttendanceID: id,
		CorrectedBy:  adminID,
		OldValue:     oldJSON,
		NewValue:     newJSON,
		Reason:       reason,
	}
	_ = s.adminRepo.CreateAuditCorrection(ctx, &corr)

	return s.adminRepo.GetAttendanceByID(ctx, id)
}

func (s *adminService) DeleteAttendance(ctx context.Context, id uuid.UUID) error {
	return s.adminRepo.DeleteAttendance(ctx, id)
}

func (s *adminService) GetUsersList(ctx context.Context) ([]model.AdminUserListItem, error) {
	return s.adminRepo.GetUsersList(ctx)
}

func (s *adminService) ListInterns(ctx context.Context, status string) ([]model.InternWithUser, error) {
	return s.internRepo.ListAllInterns(ctx, strings.TrimSpace(status))
}

func validateInternFields(name, email, university, major, startDate, endDate string, status model.InternStatus) (model.InternStatus, error) {
	if name == "" || email == "" || university == "" || major == "" {
		return "", errors.New("nama, email, universitas, dan jurusan wajib diisi")
	}
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return "", errors.New("format alamat email tidak valid")
	}
	startParsed, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return "", errors.New("format tanggal mulai tidak valid (gunakan YYYY-MM-DD)")
	}
	endParsed, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return "", errors.New("format tanggal selesai tidak valid (gunakan YYYY-MM-DD)")
	}
	if endParsed.Before(startParsed) {
		return "", errors.New("tanggal selesai tidak boleh lebih awal dari tanggal mulai")
	}
	normalizedStatus := model.InternStatus(strings.ToLower(strings.TrimSpace(string(status))))
	if normalizedStatus == "" {
		normalizedStatus = model.InternStatusActive
	}
	switch normalizedStatus {
	case model.InternStatusActive, model.InternStatusCompleted, model.InternStatusInactive:
		return normalizedStatus, nil
	default:
		return "", errors.New("status peserta tidak valid (gunakan active, completed, atau inactive)")
	}
}

func normalizeOptionalString(p *string) *string {
	if p == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*p)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func (s *adminService) CreateIntern(ctx context.Context, req *model.AdminCreateInternRequest) (*model.InternWithUser, error) {
	name := strings.TrimSpace(req.Name)
	email := strings.TrimSpace(strings.ToLower(req.Email))
	university := strings.TrimSpace(req.University)
	major := strings.TrimSpace(req.Major)
	startDate := strings.TrimSpace(req.StartDate)
	endDate := strings.TrimSpace(req.EndDate)

	status, err := validateInternFields(name, email, university, major, startDate, endDate, req.Status)
	if err != nil {
		return nil, err
	}
	if len(req.Password) < 6 {
		return nil, errors.New("kata sandi minimal 6 karakter")
	}

	existing, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("gagal memeriksa email terdaftar: %w", err)
	}
	if existing != nil {
		return nil, errors.New("alamat email sudah terdaftar di sistem")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("gagal mengenkripsi kata sandi: %w", err)
	}

	user := &model.User{
		ID:           uuid.New(),
		Name:         name,
		Email:        email,
		PasswordHash: string(hash),
		Role:         model.RoleIntern,
	}
	intern := &model.Intern{
		ID:           uuid.New(),
		UserID:       user.ID,
		University:   university,
		Major:        major,
		Phone:        normalizeOptionalString(req.Phone),
		SupervisorID: req.SupervisorID,
		StartDate:    startDate,
		EndDate:      endDate,
		Status:       status,
	}

	if err := s.adminRepo.CreateInternWithUser(ctx, user, intern); err != nil {
		return nil, err
	}

	return s.internRepo.GetWithUserByID(ctx, intern.ID)
}

func (s *adminService) UpdateIntern(ctx context.Context, internID uuid.UUID, req *model.AdminUpdateInternRequest) (*model.InternWithUser, error) {
	existingIntern, err := s.internRepo.GetWithUserByID(ctx, internID)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil data peserta magang: %w", err)
	}
	if existingIntern == nil {
		return nil, errors.New("data peserta magang tidak ditemukan")
	}

	name := strings.TrimSpace(req.Name)
	email := strings.TrimSpace(strings.ToLower(req.Email))
	university := strings.TrimSpace(req.University)
	major := strings.TrimSpace(req.Major)
	startDate := strings.TrimSpace(req.StartDate)
	endDate := strings.TrimSpace(req.EndDate)

	status, err := validateInternFields(name, email, university, major, startDate, endDate, req.Status)
	if err != nil {
		return nil, err
	}

	if !strings.EqualFold(email, existingIntern.Email) {
		existingUser, err := s.userRepo.GetByEmail(ctx, email)
		if err != nil {
			return nil, fmt.Errorf("gagal memeriksa email terdaftar: %w", err)
		}
		if existingUser != nil && existingUser.ID != existingIntern.UserID {
			return nil, errors.New("alamat email sudah digunakan akun lain")
		}
	}

	var passwordHashPtr *string
	if req.Password != nil && strings.TrimSpace(*req.Password) != "" {
		pw := *req.Password
		if len(pw) < 6 {
			return nil, errors.New("kata sandi baru minimal 6 karakter")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("gagal mengenkripsi kata sandi: %w", err)
		}
		h := string(hash)
		passwordHashPtr = &h
	}

	updatedIntern := &model.Intern{
		ID:           internID,
		UserID:       existingIntern.UserID,
		University:   university,
		Major:        major,
		Phone:        normalizeOptionalString(req.Phone),
		SupervisorID: req.SupervisorID,
		StartDate:    startDate,
		EndDate:      endDate,
		Status:       status,
	}

	if err := s.adminRepo.UpdateInternWithUser(ctx, internID, existingIntern.UserID, name, email, passwordHashPtr, updatedIntern); err != nil {
		return nil, err
	}

	return s.internRepo.GetWithUserByID(ctx, internID)
}

// Helper: parseTimeWithDate handles "16:00", "16:00:00", "2026-09-23 16:00:00+08", or RFC3339
func parseTimeWithDate(dateStr, timeStr string) (time.Time, error) {
	timeStr = strings.TrimSpace(timeStr)

	// Case 1: Already full RFC3339 / ISO
	if t, err := time.Parse(time.RFC3339, timeStr); err == nil {
		return t, nil
	}

	// Case 2: Full datetime string "2006-01-02 15:04:05" or with tz
	if t, err := time.Parse("2006-01-02 15:04:05-07", timeStr); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02 15:04:05", timeStr); err == nil {
		// Assume WITA (+08:00)
		loc := time.FixedZone("WITA", 8*3600)
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, loc), nil
	}

	// Case 3: "15:04:05" or "15:04"
	var hour, min, sec int
	if _, err := fmt.Sscanf(timeStr, "%d:%d:%d", &hour, &min, &sec); err != nil {
		if _, err := fmt.Sscanf(timeStr, "%d:%d", &hour, &min); err != nil {
			return time.Time{}, errors.New("format jam tidak valid (gunakan format JJ:MM)")
		}
	}

	var year, month, day int
	if _, err := fmt.Sscanf(dateStr, "%d-%d-%d", &year, &month, &day); err != nil {
		return time.Time{}, errors.New("format tanggal tidak valid")
	}

	loc := time.FixedZone("WITA", 8*3600)
	return time.Date(year, time.Month(month), day, hour, min, sec, 0, loc), nil
}
