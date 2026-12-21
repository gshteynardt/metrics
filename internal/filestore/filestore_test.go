package filestore

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncode(t *testing.T) {
	var buf bytes.Buffer

	err := encode(&buf,
		map[string]float64{"LastGC": 1257894000000000000},
		map[string]int64{"NumGC": 42},
	)
	require.NoError(t, err)

	assert.JSONEq(t, `[
		{"id":"NumGC","type":"counter","delta":42},
		{"id":"LastGC","type":"gauge","value":1257894000000000000}
	]`, buf.String())
}

func TestDecode_Invalid(t *testing.T) {
	tests := []struct {
		name string
		data string
	}{
		{name: "malformed JSON", data: `[{"id":`},
		{name: "gauge without value", data: `[{"id":"Alloc","type":"gauge"}]`},
		{name: "counter without delta", data: `[{"id":"PollCount","type":"counter"}]`},
		{name: "unknown type", data: `[{"id":"X","type":"unknown","value":1}]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := decode(strings.NewReader(tt.data))
			require.Error(t, err)
		})
	}
}

func TestStore_SaveLoad(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "metrics.json"))

	gauges := map[string]float64{"Alloc": 1.5}
	counters := map[string]int64{"PollCount": 10}
	require.NoError(t, s.Save(gauges, counters))

	gotGauges, gotCounters, err := s.Load()
	require.NoError(t, err)
	assert.Equal(t, gauges, gotGauges)
	assert.Equal(t, counters, gotCounters)
}

func TestStore_LoadMissingFile(t *testing.T) {
	s := New(filepath.Join(t.TempDir(), "missing.json"))

	gauges, counters, err := s.Load()
	require.NoError(t, err)
	assert.Empty(t, gauges)
	assert.Empty(t, counters)
}
