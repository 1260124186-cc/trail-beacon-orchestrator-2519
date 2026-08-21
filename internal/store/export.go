package store

import (
	"encoding/json"
	"example.com/trailbeacon/internal/domain"
)

type MemoryDump struct {
	Beacons []domain.Beacon `json:"beacons"`
	Signals []domain.Signal `json:"signals"`
}

func (m *Memory) Dump() MemoryDump {
	m.mu.RLock()
	defer m.mu.RUnlock()
	dump := MemoryDump{Beacons: make([]domain.Beacon, 0, len(m.beacons)), Signals: make([]domain.Signal, 0)}
	for _, beacon := range m.beacons {
		dump.Beacons = append(dump.Beacons, domain.CloneBeacon(beacon))
	}
	for _, items := range m.signals {
		dump.Signals = append(dump.Signals, items...)
	}
	return dump
}
func (m *Memory) MarshalJSON() ([]byte, error) { return json.Marshal(m.Dump()) }
func (m *Memory) BeaconIDs() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]string, 0, len(m.beacons))
	for id := range m.beacons {
		result = append(result, id)
	}
	return result
}
func (m *Memory) HasBeacon(id string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.beacons[id]
	return ok
}
func (m *Memory) ReplaceBeacon(beacon domain.Beacon) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.beacons[beacon.ID]; !ok {
		return false
	}
	m.beacons[beacon.ID] = beacon
	return true
}
func (m *Memory) RemoveBeacon(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.beacons[id]; !ok {
		return false
	}
	delete(m.beacons, id)
	delete(m.signals, id)
	return true
}
