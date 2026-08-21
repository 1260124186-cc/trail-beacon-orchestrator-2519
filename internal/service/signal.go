package service

import (
	"example.com/trailbeacon/internal/aggregation"
	"example.com/trailbeacon/internal/clock"
	"example.com/trailbeacon/internal/domain"
	"example.com/trailbeacon/internal/store"
	"example.com/trailbeacon/internal/validation"
)

type SignalService struct {
	Store *store.Memory
	Clock clock.Clock
}

func NewSignalService(s *store.Memory, c clock.Clock) *SignalService {
	return &SignalService{Store: s, Clock: c}
}
func (s *SignalService) Ingest(id string, signal domain.Signal) (domain.Beacon, error) {
	signal.BeaconID = id
	signal = validation.NormalizeSignal(signal)
	if err := validation.SignalInput(signal.RecordedAt, signal.Battery, signal.Temperature, s.Clock.Now()); err != nil {
		return domain.Beacon{}, err
	}
	if _, ok := s.Store.GetBeacon(id); !ok {
		return domain.Beacon{}, domain.ErrBeaconNotFound
	}
	now := s.Clock.Now()
	signal.ReceivedAt = now
	beacon, committed := s.Store.UpdateBeaconWithSignal(id, signal, func(b *domain.Beacon) bool {
		if b.IsSilent(now) {
			return false
		}
		b.ApplySignal(signal)
		*b = aggregation.Refresh(*b, now)
		b.Version++
		return true
	})
	if !committed {
		return domain.Beacon{}, domain.ErrBeaconSilenced
	}
	return beacon, nil
}
func (s *SignalService) Latest(id string) (domain.Signal, error) {
	signal, ok := s.Store.LatestSignal(id)
	if !ok {
		return domain.Signal{}, domain.ErrSignalTooOld
	}
	return signal, nil
}
