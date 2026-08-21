package service

import (
	"context"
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
	return s.IngestContext(context.Background(), id, signal)
}

func (s *SignalService) IngestContext(ctx context.Context, id string, signal domain.Signal) (domain.Beacon, error) {
	_ = ctx
	b, ok := s.Store.GetBeacon(id)
	if !ok {
		return domain.Beacon{}, domain.ErrBeaconNotFound
	}
	signal.BeaconID = id
	signal = validation.NormalizeSignal(signal)
	if err := validation.SignalInput(signal.RecordedAt, signal.Battery, signal.Temperature, s.Clock.Now()); err != nil {
		return domain.Beacon{}, err
	}
	if b.IsSilent(s.Clock.Now()) {
		return domain.Beacon{}, domain.ErrBeaconSilenced
	}
	signal.ReceivedAt = s.Clock.Now()
	b.ApplySignal(signal)
	b = aggregation.Refresh(b, s.Clock.Now())
	s.Store.SaveBeacon(b)
	s.Store.AddSignalContext(ctx, signal)
	return b, nil
}
func (s *SignalService) Latest(id string) (domain.Signal, error) {
	signal, ok := s.Store.LatestSignal(id)
	if !ok {
		return domain.Signal{}, domain.ErrSignalTooOld
	}
	return signal, nil
}
