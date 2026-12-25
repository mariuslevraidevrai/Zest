package zest

import (
	"math/bits"
	"sync/atomic"
)

var (
	strictMode atomic.Bool
	wipeOnFree atomic.Bool
)

// SetStrict enables or disables strict checks that panic on invalid inputs.
func SetStrict(enabled bool) {
	strictMode.Store(enabled)
}

// SetWipeOnFree enables or disables wiping used bytes inside Free.
// Disabling it reduces overhead when buffers do not hold sensitive data.
func SetWipeOnFree(enabled bool) {
	wipeOnFree.Store(enabled)
}

// Free validates buffer capacity, optionally wipes used bytes, and returns *Buffer to its pool.
func Free(b *Buffer) {
	if b == nil {
		return
	}

	freeCount.Add(1)

	if wipeOnFree.Load() && len(b.data) > 0 {
		clear(b.data)
	}

	c := cap(b.data)
	if b.idx == -2 {
		if c > maxLargeBytes {
			if strictMode.Load() {
				panic("zest: large buffer capacity exceeds maxLargeBytes")
			}
			b.data = b.data[:0]
			b.idx = -1
			return
		}
		b.data = b.data[:0]
		largePool.Put(b)
		return
	}

	minCap := 1 << minBits
	maxCap := 1 << maxBits

	if c < minCap || c > maxCap || c&(c-1) != 0 {
		if strictMode.Load() {
			panic("zest: invalid buffer capacity in Free")
		}
		b.data = b.data[:0]
		b.idx = -1
		return
	}

	idx := bits.Len(uint(c)) - 1 - minBits
	if idx < 0 || idx >= numBuckets {
		if strictMode.Load() {
			panic("zest: bucket index out of range in Free")
		}
		b.data = b.data[:0]
		b.idx = -1
		return
	}

	b.data = b.data[:0]
	b.idx = idx
	buckets[idx].Put(b)
}