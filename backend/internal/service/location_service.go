package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/google/uuid"

	"bps-attendance-backend/internal/model"
	"bps-attendance-backend/internal/repository"
)

type UpdateLocationRequest struct {
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Radius    float64 `json:"radius"`
	Status    string  `json:"status"`
}

type LocationService interface {
	GetActiveLocation(ctx context.Context) (*model.Location, error)
	GetAllLocations(ctx context.Context) ([]model.Location, error)
	UpdateLocation(ctx context.Context, id uuid.UUID, req *UpdateLocationRequest) (*model.Location, error)
}

type locationService struct {
	locRepo repository.LocationRepository
}

func NewLocationService(locRepo repository.LocationRepository) LocationService {
	return &locationService{locRepo: locRepo}
}

func (s *locationService) GetActiveLocation(ctx context.Context) (*model.Location, error) {
	return s.locRepo.GetActiveLocation(ctx)
}

func (s *locationService) GetAllLocations(ctx context.Context) ([]model.Location, error) {
	return s.locRepo.GetAllLocations(ctx)
}

func (s *locationService) UpdateLocation(ctx context.Context, id uuid.UUID, req *UpdateLocationRequest) (*model.Location, error) {
	loc, err := s.locRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("error finding location: %w", err)
	}
	if loc == nil {
		return nil, errors.New("location not found")
	}

	if strings.TrimSpace(req.Name) != "" {
		loc.Name = strings.TrimSpace(req.Name)
	}
	if req.Latitude != 0 {
		if math.IsNaN(req.Latitude) || math.IsInf(req.Latitude, 0) || req.Latitude < -90 || req.Latitude > 90 {
			return nil, errors.New("latitude harus berada di antara -90 dan 90")
		}
		loc.Latitude = req.Latitude
	}
	if req.Longitude != 0 {
		if math.IsNaN(req.Longitude) || math.IsInf(req.Longitude, 0) || req.Longitude < -180 || req.Longitude > 180 {
			return nil, errors.New("longitude harus berada di antara -180 dan 180")
		}
		loc.Longitude = req.Longitude
	}
	if req.Radius > 0 {
		if math.IsNaN(req.Radius) || math.IsInf(req.Radius, 0) || req.Radius < 10 || req.Radius > 10000 {
			return nil, errors.New("radius geofence harus berada di antara 10 dan 10000 meter")
		}
		loc.Radius = req.Radius
	}
	if strings.TrimSpace(req.Status) != "" {
		status := strings.ToLower(strings.TrimSpace(req.Status))
		if status != "active" && status != "inactive" {
			return nil, errors.New("status lokasi harus 'active' atau 'inactive'")
		}
		loc.Status = status
	}

	if err := s.locRepo.UpdateLocation(ctx, loc); err != nil {
		return nil, fmt.Errorf("failed to update location: %w", err)
	}

	return loc, nil
}
