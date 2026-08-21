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
	// 请求生命周期已结束（取消或连接断开）则直接放弃，不写入信标状态与信号历史
	if err := ctx.Err(); err != nil {
		return domain.Beacon{}, domain.ErrRequestCanceled
	}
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
	// 落盘前最后确认请求仍有效，避免校验窗口期内取消仍写入信标状态
	if err := ctx.Err(); err != nil {
		return domain.Beacon{}, domain.ErrRequestCanceled
	}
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
