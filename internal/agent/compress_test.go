package agent

import (
	"bytes"
	"compress/gzip"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompress(t *testing.T) {
	data := []byte(`{"id":"Alloc","type":"gauge","value":1.5}`)

	got, err := compress(data)
	require.NoError(t, err)

	zr, err := gzip.NewReader(bytes.NewReader(got))
	require.NoError(t, err)

	out, err := io.ReadAll(zr)
	require.NoError(t, err)
	assert.Equal(t, data, out)
}
