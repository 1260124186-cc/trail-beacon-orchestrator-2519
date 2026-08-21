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
	if !ok {
		return domain.Beacon{}, false
	}
	return domain.CloneBeacon(b), true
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

// UpdateBeacon 在写锁内原子完成"读取-变更-写回"，保证同一 beacon 的并发写串行化。
// mutate 操作 beacon 副本；返回 true 表示提交写回，false 表示放弃本次变更。
// 第二个返回值表示是否提交成功（beacon 不存在时也返回 false）。
func (m *Memory) UpdateBeacon(id string, mutate func(beacon *domain.Beacon) bool) (domain.Beacon, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	current, ok := m.beacons[id]
	if !ok {
		return domain.Beacon{}, false
	}
	updated := domain.CloneBeacon(current)
	if !mutate(&updated) {
		return domain.CloneBeacon(current), false
	}
	m.beacons[id] = updated
	return domain.CloneBeacon(updated), true
}

// UpdateBeaconWithSignal 在写锁内原子完成 beacon 状态变更与信号追加，
// 保证"最近信号"与"健康等级"在同一临界区落库，二者不会割裂。
// mutate 返回 false 时既不写回 beacon 也不追加 signal（用于静默等放弃场景）。
func (m *Memory) UpdateBeaconWithSignal(id string, signal domain.Signal, mutate func(beacon *domain.Beacon) bool) (domain.Beacon, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	current, ok := m.beacons[id]
	if !ok {
		return domain.Beacon{}, false
	}
	updated := domain.CloneBeacon(current)
	if !mutate(&updated) {
		return domain.CloneBeacon(current), false
	}
	m.beacons[id] = updated
	signal.BeaconID = id
	m.signals[id] = append(m.signals[id], signal)
	return domain.CloneBeacon(updated), true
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
