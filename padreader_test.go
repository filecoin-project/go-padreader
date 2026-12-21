package padreader

import (
	"bytes"
	"testing"

	"github.com/filecoin-project/go-state-types/abi"

	"github.com/stretchr/testify/assert"
)

func TestComputePaddedSize(t *testing.T) {
	assert.Equal(t, abi.UnpaddedPieceSize(1040384), PaddedSize(1000000))

	assert.Equal(t, abi.UnpaddedPieceSize(127), PaddedSize(1))
	assert.Equal(t, abi.UnpaddedPieceSize(127), PaddedSize(32))
	assert.Equal(t, abi.UnpaddedPieceSize(127), PaddedSize(127))
	assert.Equal(t, abi.UnpaddedPieceSize(254), PaddedSize(128))

	assert.Equal(t, abi.UnpaddedPieceSize(1016), PaddedSize(548))
	assert.Equal(t, abi.UnpaddedPieceSize(1016), PaddedSize(1015))
	assert.Equal(t, abi.UnpaddedPieceSize(1016), PaddedSize(1016))
	assert.Equal(t, abi.UnpaddedPieceSize(2032), PaddedSize(1017))

	assert.Equal(t, abi.UnpaddedPieceSize(2032), PaddedSize(1024))
	assert.Equal(t, abi.UnpaddedPieceSize(4064), PaddedSize(2048))
}

func TestNewInflatorRejectsInvalidSubMinPowerOfTwo(t *testing.T) {
	// Sub-127 powers of two (e.g. 64, 32, 16, 8, 4, 2, 1) have Padded() == targetSize,
	// which is a power of two and previously bypassed the OnesCount64 check.
	for _, sz := range []abi.UnpaddedPieceSize{1, 2, 4, 8, 16, 32, 64} {
		_, err := NewInflator(bytes.NewReader([]byte("a")), 1, sz)
		assert.Error(t, err, "expected error for invalid targetSize=%d", sz)
	}
	// Valid targetSize=127 must still succeed.
	_, err := NewInflator(bytes.NewReader([]byte("a")), 1, 127)
	assert.NoError(t, err)
}
