package store

import (
	"sync"
	"time"

	"beaconbattery/internal/domain"
)

// MemoryStore 内存存储实现，使用读写锁保护并发访问
type MemoryStore struct {
	mu            sync.RWMutex
	beacons       map[string]domain.Beacon
	batteries     map[string]domain.Battery
	installations map[string]domain.InstallationRecord
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		beacons:       make(map[string]domain.Beacon),
		batteries:     make(map[string]domain.Battery),
		installations: make(map[string]domain.InstallationRecord),
	}
}

func (s *MemoryStore) SaveBeacon(b domain.Beacon) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.beacons[b.ID] = b
	return nil
}

func (s *MemoryStore) GetBeacon(id string) (domain.Beacon, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.beacons[id]
	if !ok {
		return domain.Beacon{}, domain.ErrBeaconNotFound
	}
	return b, nil
}

func (s *MemoryStore) SaveBattery(b domain.Battery) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.batteries[b.ID] = b
	return nil
}

func (s *MemoryStore) GetBattery(id string) (domain.Battery, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.batteries[id]
	if !ok {
		return domain.Battery{}, domain.ErrNotFound
	}
	return b, nil
}

func (s *MemoryStore) UpdateBatteryStatus(id string, status domain.BatteryStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.batteries[id]
	if !ok {
		return domain.ErrNotFound
	}
	b.Status = status
	s.batteries[id] = b
	return nil
}

func (s *MemoryStore) SaveInstallation(rec domain.InstallationRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.installations[rec.ID] = rec
	return nil
}

func (s *MemoryStore) GetInstallation(id string) (domain.InstallationRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rec, ok := s.installations[id]
	if !ok {
		return domain.InstallationRecord{}, domain.ErrNotFound
	}
	return rec, nil
}

func (s *MemoryStore) GetActiveInstallationByBeacon(beaconID string) (domain.InstallationRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, rec := range s.installations {
		if rec.BeaconID == beaconID && rec.RemovedAt == nil {
			return rec, nil
		}
	}
	return domain.InstallationRecord{}, domain.ErrNotFound
}

func (s *MemoryStore) ListActiveInstallations() []domain.InstallationRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []domain.InstallationRecord
	for _, rec := range s.installations {
		if rec.RemovedAt == nil {
			result = append(result, rec)
		}
	}
	return result
}

func (s *MemoryStore) UpdateInstallationRemove(id string, removedAt time.Time, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.installations[id]
	if !ok {
		return domain.ErrNotFound
	}
	if rec.RemovedAt != nil {
		return domain.ErrAlreadyRemoved
	}
	if removedAt.Before(rec.InstalledAt) {
		return domain.ErrInvalidTime
	}
	rec.RemovedAt = &removedAt
	rec.RemoveReason = reason
	s.installations[id] = rec
	return nil
}
