package repository

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeSaver records the last saved snapshot and the number of saves.
// If err is set, Save fails with it.
type fakeSaver struct {
	gauges   map[string]float64
	counters map[string]int64
	calls    int
	err      error
}

func (f *fakeSaver) Save(gauges map[string]float64, counters map[string]int64) error {
	f.calls++
	if f.err != nil {
		return f.err
	}

	f.gauges, f.counters = gauges, counters

	return nil
}

func TestPersistentStorage_SyncSave(t *testing.T) {
	saver := &fakeSaver{}
	s := NewPersistentStorage(NewMemStorage(), saver, true)

	require.NoError(t, s.UpdateGauge("Alloc", 1.5))
	assert.Equal(t, 1, saver.calls)
	assert.Equal(t, map[string]float64{"Alloc": 1.5}, saver.gauges)

	total, err := s.UpdateCounter("PollCount", 5)
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Equal(t, 2, saver.calls)
	assert.Equal(t, map[string]int64{"PollCount": 5}, saver.counters)
}

func TestPersistentStorage_NoSaveWithoutSync(t *testing.T) {
	saver := &fakeSaver{}
	s := NewPersistentStorage(NewMemStorage(), saver, false)

	require.NoError(t, s.UpdateGauge("Alloc", 1.5))
	_, err := s.UpdateCounter("PollCount", 5)
	require.NoError(t, err)

	assert.Zero(t, saver.calls)
}

func TestPersistentStorage_SyncSaveError(t *testing.T) {
	saveErr := errors.New("disk full")
	saver := &fakeSaver{err: saveErr}
	s := NewPersistentStorage(NewMemStorage(), saver, true)

	require.ErrorIs(t, s.UpdateGauge("Alloc", 1.5), saveErr)

	_, err := s.UpdateCounter("PollCount", 5)
	require.ErrorIs(t, err, saveErr)

	_, ok := s.GetGauge("Alloc")
	assert.False(t, ok)
	_, ok = s.GetCounter("PollCount")
	assert.False(t, ok)

	saver.err = nil
	total, err := s.UpdateCounter("PollCount", 5)
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Equal(t, map[string]int64{"PollCount": 5}, saver.counters)
}

func TestPersistentStorage_Save(t *testing.T) {
	saver := &fakeSaver{}
	s := NewPersistentStorage(NewMemStorage(), saver, false)

	require.NoError(t, s.UpdateGauge("Alloc", 1.5))
	_, err := s.UpdateCounter("PollCount", 5)
	require.NoError(t, err)

	require.NoError(t, s.Save())
	assert.Equal(t, 1, saver.calls)
	assert.Equal(t, map[string]float64{"Alloc": 1.5}, saver.gauges)
	assert.Equal(t, map[string]int64{"PollCount": 5}, saver.counters)
}
