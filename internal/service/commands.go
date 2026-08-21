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
	beacon, ok := c.Store.UpdateBeacon(id, func(b *domain.Beacon) bool {
		b.Status = domain.StatusActive
		b.Risk = domain.RiskNormal
		b.SilenceUntil = nil
		b.Version++
		return true
	})
	if !ok {
		return domain.Beacon{}, domain.ErrBeaconNotFound
	}
	return beacon, nil
}
func (c *CommandService) ScheduleSilence(id string, duration time.Duration) (domain.Beacon, error) {
	if duration <= 0 {
		return domain.Beacon{}, domain.ErrInvalidBeacon
	}
	until := c.Clock.Now().Add(duration)
	beacon, ok := c.Store.UpdateBeacon(id, func(b *domain.Beacon) bool {
		b.Status = domain.StatusSilenced
		b.SilenceUntil = &until
		b.Version++
		return true
	})
	if !ok {
		return domain.Beacon{}, domain.ErrBeaconNotFound
	}
	return beacon, nil
}
func (c *CommandService) Touch(id string) (domain.Beacon, error) {
	now := c.Clock.Now()
	beacon, ok := c.Store.UpdateBeacon(id, func(b *domain.Beacon) bool {
		b.LastSignalAt = &now
		b.Version++
		return true
	})
	if !ok {
		return domain.Beacon{}, domain.ErrBeaconNotFound
	}
	return beacon, nil
}
func (c *CommandService) Version(id string) (uint64, error) {
	b, ok := c.Store.GetBeacon(id)
	if !ok {
		return 0, domain.ErrBeaconNotFound
	}
	return b.Version, nil
}
