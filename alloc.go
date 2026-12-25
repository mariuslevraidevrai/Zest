package zest

import (
	"math/bits"
	"sync"
	"sync/atomic"
)

const (
	minBits       = 6       // 64 bytes
	maxBits       = 20      // 1 MB
	numBuckets    = maxBits - minBits + 1
	maxLargeBytes = 4 << 20 // 4 MB cap for pooled large buffers
)

var (
	buckets   [numBuckets]sync.Pool
	largePool sync.Pool

	statsEnabled atomic.Bool
	allocCount   atomic.Uint64
	freeCount    atomic.Uint64
	growCount    atomic.Uint64
)

// Stats holds atomic counters for Zest operations when stats are enabled.
type Stats struct {
	Allocs uint64
	Frees  uint64
	Grows  uint64
}

// SetStatsEnabled enables or disables atomic counter updates on Alloc, Free, and Grow.
// Disabling stats (default) removes atomic contention on hot paths.
func SetStatsEnabled(enabled bool) {
	statsEnabled.Store(enabled)
}

// GetStats returns a snapshot of Zest counters.
func GetStats() Stats {
	return Stats{
		Allocs: allocCount.Load(),
		Frees:  freeCount.Load(),
		Grows:  growCount.Load(),
	}
}

// ResetStats resets all Zest counters to zero.
func ResetStats() {
	allocCount.Store(0)
	freeCount.Store(0)
	growCount.Store(0)
}

func init() {
	for i := range numBuckets {
		capSize := 1 << (minBits + i)
		idx := i
		buckets[i].New = func() any {
			return &Buffer{
				data: make([]byte, 0, capSize),
				idx:  idx,
			}
		}
	}

	largePool.New = func() any {
		return &Buffer{
			data: make([]byte, 0, 1<<minBits),
			idx:  -2,
		}
	}
}

// Alloc returns a *Buffer with capacity at least size.
func Alloc(size int) *Buffer {
	if statsEnabled.Load() {
		allocCount.Add(1)
	}

	if size <= 0 {
		size = 1 << minBits
	}

	idx := bucketIndex(size)
	if idx >= numBuckets {
		if size <= maxLargeBytes {
			buf := largePool.Get().(*Buffer)
			if cap(buf.data) < size {
				buf.data = make([]byte, 0, size)
			}
			buf.data = buf.data[:0]
			buf.idx = -2
			return buf
		}

		return &Buffer{
			data: make([]byte, 0, size),
			idx:  -1,
		}
	}

	buf := buckets[idx].Get().(*Buffer)
	expectedCap := 1 << (minBits + idx)
	if cap(buf.data) < expectedCap {
		buf.data = make([]byte, 0, expectedCap)
	}
	buf.data = buf.data[:0]
	buf.idx = idx
	return buf
}

func bucketIndex(size int) int {
	if size <= (1 << minBits) {
		return 0
	}
	return bits.Len(uint(size-1)) - minBits
}