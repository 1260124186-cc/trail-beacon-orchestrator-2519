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

// BeginBeaconUpdate 锁定单个信标，串行化该节点的写操作。
// 不持有 Memory 读写锁，避免 Commit 写回时自死锁。
func (m *Memory) BeginBeaconUpdate(id string) (*Transaction, error) {
	m.updateLocker.Lock(id)
	if _, ok := m.GetBeacon(id); !ok {
		m.updateLocker.Unlock(id)
		return nil, domain.ErrBeaconNotFound
	}
	b, _ := m.GetBeacon(id)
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
	t.store.updateLocker.Unlock(t.lockKey)
	return nil
}
func (t *Transaction) Rollback() {
	if t.committed {
		return
	}
	t.committed = true
	t.store.updateLocker.Unlock(t.lockKey)
}
func (t *Transaction) IsCommitted() bool { return t.committed }
