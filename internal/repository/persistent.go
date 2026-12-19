package repository

import "sync"

// Saver persists a snapshot of metrics.
type Saver interface {
	Save(gauges map[string]float64, counters map[string]int64) error
}

// PersistentStorage is a MemStorage that persists its snapshots with a Saver.
type PersistentStorage struct {
	*MemStorage

	saver    Saver
	syncSave bool
	mu       sync.Mutex
}

// NewPersistentStorage wraps mem; with syncSave every update is saved immediately.
func NewPersistentStorage(mem *MemStorage, saver Saver, syncSave bool) *PersistentStorage {
	return &PersistentStorage{
		MemStorage: mem,
		saver:      saver,
		syncSave:   syncSave,
	}
}

// UpdateGauge stores the gauge and saves the snapshot in sync mode.
func (p *PersistentStorage) UpdateGauge(name string, value float64) error {
	if err := p.MemStorage.UpdateGauge(name, value); err != nil {
		return err
	}

	return p.saveIfSync()
}

// UpdateCounter stores the counter and saves the snapshot in sync mode.
func (p *PersistentStorage) UpdateCounter(name string, delta int64) (int64, error) {
	total, err := p.MemStorage.UpdateCounter(name, delta)
	if err != nil {
		return 0, err
	}

	if err := p.saveIfSync(); err != nil {
		return 0, err
	}

	return total, nil
}

// Save writes the current snapshot. It is safe for concurrent use:
// a later call never writes an older snapshot than an earlier one.
func (p *PersistentStorage) Save() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.saver.Save(p.ListMetrics())
}

func (p *PersistentStorage) saveIfSync() error {
	if !p.syncSave {
		return nil
	}

	return p.Save()
}
