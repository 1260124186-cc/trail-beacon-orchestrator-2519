package service

import (
	"example.com/trailbeacon/internal/domain"
	"sync"
	"time"
)

type Metrics struct {
	mu         sync.RWMutex
	registered int
	accepted   int
	rejected   int
	lastSignal time.Time
}

func NewMetrics() *Metrics           { return &Metrics{} }
func (m *Metrics) BeaconRegistered() { m.mu.Lock(); m.registered++; m.mu.Unlock() }
func (m *Metrics) SignalAccepted(at time.Time) {
	m.mu.Lock()
	m.accepted++
	m.lastSignal = at
	m.mu.Unlock()
}
func (m *Metrics) SignalRejected() { m.mu.Lock(); m.rejected++; m.mu.Unlock() }
func (m *Metrics) Snapshot() map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return map[string]any{"registered": m.registered, "accepted": m.accepted, "rejected": m.rejected, "last_signal": m.lastSignal}
}
func (m *Metrics) TotalEvents() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.registered + m.accepted + m.rejected
}
func (m *Metrics) Healthy() bool { m.mu.RLock(); defer m.mu.RUnlock(); return m.rejected == 0 }
func (m *Metrics) ObserveBeacon(beacon domain.Beacon) {
	if beacon.ID != "" {
		m.BeaconRegistered()
	}
}
func (m *Metrics) Registered() int       { m.mu.RLock(); defer m.mu.RUnlock(); return m.registered }
func (m *Metrics) Accepted() int         { m.mu.RLock(); defer m.mu.RUnlock(); return m.accepted }
func (m *Metrics) Rejected() int         { m.mu.RLock(); defer m.mu.RUnlock(); return m.rejected }
func (m *Metrics) LastSignal() time.Time { m.mu.RLock(); defer m.mu.RUnlock(); return m.lastSignal }
