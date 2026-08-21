package store

import (
	"example.com/trailbeacon/internal/domain"
	"fmt"
)

type Transaction struct {
	store     *Memory
	beacon    domain.Beacon
	lockKey   string
	committed bool
}

func (m *Memory) BeginBeaconUpdate(id string) (*Transaction, error) {
	m.mu.Lock()
	b, ok := m.beacons[id]
	if !ok {
		m.mu.Unlock()
		return nil, domain.ErrBeaconNotFound
	}
	return &Transaction{store: m, beacon: b, lockKey: id}, nil
}
func (t *Transaction) Beacon() domain.Beacon          { return t.beacon }
func (t *Transaction) SetBeacon(beacon domain.Beacon) { t.beacon = beacon }
func (t *Transaction) Commit() error {
	if t.committed {
		return fmt.Errorf("transaction already committed")
	}
	t.store.SaveBeacon(t.beacon)
	t.committed = true
	return nil
}
func (t *Transaction) Rollback() {
	if t.committed {
		return
	}
	t.store.mu.Unlock()
	t.committed = true
}
func (t *Transaction) IsCommitted() bool { return t.committed }
