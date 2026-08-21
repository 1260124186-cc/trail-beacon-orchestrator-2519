package store

import "sync"

type KeyLocker struct {
	mu   sync.Mutex
	keys map[string]*sync.Mutex
}

func NewKeyLocker() *KeyLocker { return &KeyLocker{keys: make(map[string]*sync.Mutex)} }
func (k *KeyLocker) Lock(key string) {
	k.mu.Lock()
	item := k.keys[key]
	if item == nil {
		item = &sync.Mutex{}
		k.keys[key] = item
	}
	k.mu.Unlock()
	item.Lock()
}
func (k *KeyLocker) Unlock(key string) {
	k.mu.Lock()
	item := k.keys[key]
	k.mu.Unlock()
	if item != nil {
		item.Unlock()
	}
}

func (k *KeyLocker) LockCount() int {
	k.mu.Lock()
	defer k.mu.Unlock()
	return len(k.keys)
}
func (k *KeyLocker) Size() int { k.mu.Lock(); defer k.mu.Unlock(); return len(k.keys) }
func (k *KeyLocker) Clear()    { k.mu.Lock(); defer k.mu.Unlock(); k.keys = make(map[string]*sync.Mutex) }
func (k *KeyLocker) Has(key string) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	_, ok := k.keys[key]
	return ok
}
