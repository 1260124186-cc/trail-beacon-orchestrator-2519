package store

import (
	"example.com/trailbeacon/internal/domain"
	"fmt"
)

type Transaction struct {
	store     *Memory
	beacon    domain.Beacon
	committed bool
}

func (m *Memory) BeginBeaconUpdate(id string) (*Transaction, error) {
	b, ok := m.GetBeacon(id)
	if !ok {
		return nil, domain.ErrBeaconNotFound
	}
	return &Transaction{store: m, beacon: b}, nil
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
func (t *Transaction) Rollback()         { t.committed = true }
func (t *Transaction) IsCommitted() bool { return t.committed }
