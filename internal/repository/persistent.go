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

// UpdateGauge stores the gauge. In sync mode it first saves a snapshot
// with the new value and changes memory only if the save succeeds.
func (p *PersistentStorage) UpdateGauge(name string, value float64) error {
	if !p.syncSave {
		return p.MemStorage.UpdateGauge(name, value)
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	gauges, counters := p.ListMetrics()
	gauges[name] = value
	if err := p.saver.Save(gauges, counters); err != nil {
		return err
	}

	return p.MemStorage.UpdateGauge(name, value)
}

// UpdateCounter adds delta to the counter. In sync mode it first saves a snapshot
// with the new total and changes memory only if the save succeeds,
// so a retried request after an error does not add the delta twice.
func (p *PersistentStorage) UpdateCounter(name string, delta int64) (int64, error) {
	if !p.syncSave {
		return p.MemStorage.UpdateCounter(name, delta)
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	gauges, counters := p.ListMetrics()
	counters[name] += delta
	if err := p.saver.Save(gauges, counters); err != nil {
		return 0, err
	}

	return p.MemStorage.UpdateCounter(name, delta)
}

// Save writes the current snapshot. It is safe for concurrent use:
// a later call never writes an older snapshot than an earlier one.
func (p *PersistentStorage) Save() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.saver.Save(p.ListMetrics())
}
