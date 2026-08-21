package store

import (
	"example.com/trailbeacon/internal/domain"
	"sort"
	"sync"
)

type Memory struct {
	mu      sync.RWMutex
	beacons map[string]domain.Beacon
	signals map[string][]domain.Signal
}

func NewMemory() *Memory {
	return &Memory{beacons: make(map[string]domain.Beacon), signals: make(map[string][]domain.Signal)}
}
func (m *Memory) CreateBeacon(beacon domain.Beacon) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.beacons[beacon.ID]; ok {
		return domain.ErrBeaconExists
	}
	m.beacons[beacon.ID] = beacon
	return nil
}
func (m *Memory) GetBeacon(id string) (domain.Beacon, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.beacons[id]
	return b, ok
}
func (m *Memory) SaveBeacon(beacon domain.Beacon) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.beacons[beacon.ID] = beacon
}
func (m *Memory) AddSignal(signal domain.Signal) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.signals[signal.BeaconID] = append(m.signals[signal.BeaconID], signal)
}
func (m *Memory) ListByRoute(route string) []domain.Beacon {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]domain.Beacon, 0)
	for _, b := range m.beacons {
		if b.Route == route {
			result = append(result, b)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}
func (m *Memory) ListSignals(id string) []domain.Signal {
	m.mu.RLock()
	defer m.mu.RUnlock()
	source := m.signals[id]
	result := make([]domain.Signal, len(source))
	copy(result, source)
	return result
}
func (m *Memory) CountRoute(route string) int { return len(m.ListByRoute(route)) }
func (m *Memory) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.beacons = make(map[string]domain.Beacon)
	m.signals = make(map[string][]domain.Signal)
}

func (m *Memory) SaveBeaconIfNewer(beacon domain.Beacon) {
	m.mu.Lock()
	defer m.mu.Unlock()
	current, ok := m.beacons[beacon.ID]
	if !ok || current.LastSignalAt == nil || beacon.LastSignalAt == nil || !beacon.LastSignalAt.Before(*current.LastSignalAt) {
		m.beacons[beacon.ID] = beacon
	}
}
