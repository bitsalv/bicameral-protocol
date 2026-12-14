package wire

import (
	"crypto/sha256"
	"encoding/binary"
)

// PeriodMS is stable on the wire. The seed is encoded as signed int64 in
// big-endian two's complement before hashing.
func PeriodMS(seed int64) int64 {
	var data [8]byte
	binary.BigEndian.PutUint64(data[:], uint64(seed))
	sum := sha256.Sum256(data[:])
	return 3000 + int64(binary.BigEndian.Uint64(sum[:8])%5)*500
}
