package service

import (
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/store"
	"time"
)

type CommandService struct {
	Store *store.Memory
	Clock clock.Clock
}

func NewCommandService(s *store.Memory, c clock.Clock) *CommandService {
	return &CommandService{Store: s, Clock: c}
}
func (c *CommandService) ResumeBeacon(id string) (domain.Beacon, error) {
	tx, err := c.Store.BeginBeaconUpdate(id)
	if err != nil {
		return domain.Beacon{}, err
	}
	b := tx.Beacon()
	b.Status = domain.StatusActive
	b.Risk = domain.RiskNormal
	b.SilenceUntil = nil
	b.Version++
	tx.SetBeacon(b)
	if err := tx.Commit(); err != nil {
		return domain.Beacon{}, err
	}
	return b, nil
}
func (c *CommandService) ScheduleSilence(id string, duration time.Duration) (domain.Beacon, error) {
	if duration <= 0 {
		return domain.Beacon{}, domain.ErrInvalidBeacon
	}
	tx, err := c.Store.BeginBeaconUpdate(id)
	if err != nil {
		return domain.Beacon{}, err
	}
	b := tx.Beacon()
	until := c.Clock.Now().Add(duration)
	b.Status = domain.StatusSilenced
	b.SilenceUntil = &until
	b.Version++
	tx.SetBeacon(b)
	if err = tx.Commit(); err != nil {
		return domain.Beacon{}, err
	}
	return b, nil
}
func (c *CommandService) Touch(id string) (domain.Beacon, error) {
	tx, err := c.Store.BeginBeaconUpdate(id)
	if err != nil {
		return domain.Beacon{}, err
	}
	b := tx.Beacon()
	now := c.Clock.Now()
	b.LastSignalAt = &now
	b.Version++
	tx.SetBeacon(b)
	if err = tx.Commit(); err != nil {
		return domain.Beacon{}, err
	}
	return b, nil
}
func (c *CommandService) Version(id string) (uint64, error) {
	b, ok := c.Store.GetBeacon(id)
	if !ok {
		return 0, domain.ErrBeaconNotFound
	}
	return b.Version, nil
}
