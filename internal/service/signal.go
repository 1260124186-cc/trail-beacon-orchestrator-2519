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
	b, ok := s.Store.GetBeacon(id)
	if !ok {
		return domain.Beacon{}, domain.ErrBeaconNotFound
	}
	signal.BeaconID = id
	signal = validation.NormalizeSignal(signal)
	if err := validation.SignalInput(signal.RecordedAt, signal.Battery, signal.Temperature, s.Clock.Now()); err != nil {
		// 过期或越界的信号直接拒绝，不更新节点时间与风险状态。
		return domain.Beacon{}, err
	}
	if b.IsSilent(s.Clock.Now()) {
		return domain.Beacon{}, domain.ErrBeaconSilenced
	}
	signal.ReceivedAt = s.Clock.Now()
	b.ApplySignal(signal)
	b = aggregation.Refresh(b, s.Clock.Now())
	s.Store.RecordSignal(b, signal)
	return b, nil
}
func (s *SignalService) Latest(id string) (domain.Signal, error) {
	signal, ok := s.Store.LatestSignal(id)
	if !ok {
		return domain.Signal{}, domain.ErrSignalTooOld
	}
	return signal, nil
}
