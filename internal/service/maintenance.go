package service

import (
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/normalize"
	"example.com/trailbeacon/internal/store"
	"example.com/trailbeacon/internal/validation"
)

type MaintenanceService struct {
	Store *store.Memory
	Clock clock.Clock
}

func NewMaintenanceService(s *store.Memory, c clock.Clock) *MaintenanceService {
	return &MaintenanceService{Store: s, Clock: c}
}
func (s *MaintenanceService) Record(id, note, operator string) (domain.Beacon, error) {
	if err := validation.MaintenanceInput(note, operator); err != nil {
		return domain.Beacon{}, err
	}
	tx, err := s.Store.BeginBeaconUpdate(normalize.Identifier(id))
	if err != nil {
		return domain.Beacon{}, err
	}
	b := tx.Beacon()
	defer tx.Rollback()
	b.ApplyMaintenance(domain.MaintenanceNote{Note: normalize.Note(note), Operator: normalize.Operator(operator), RecordedAt: s.Clock.Now()})
	tx.SetBeacon(b)
	if err := tx.Commit(); err != nil {
		return domain.Beacon{}, err
	}
	return b, nil
}
func (s *MaintenanceService) Clear(id string) (domain.Beacon, error) {
	tx, err := s.Store.BeginBeaconUpdate(id)
	if err != nil {
		return domain.Beacon{}, err
	}
	b := tx.Beacon()
	b.Status = domain.StatusActive
	b.MaintenanceNote = nil
	b.Version++
	tx.SetBeacon(b)
	if err := tx.Commit(); err != nil {
		return domain.Beacon{}, err
	}
	return b, nil
}
