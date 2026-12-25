package main

import (
	"bytes"
	"fmt"
	"io"
	"runtime"
	"time"
	"zest"
)

// sink forces slices to escape to the heap so standard slices cannot stay on the stack.
var sink []byte

func consumeBytes(b []byte) {
	sink = b
}

func main() {
	zest.SetWipeOnFree(false)
	zest.ResetStats()

	const iters = 100_000

	// 1. Zest escaping buffer (256 B)
	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	t0 := time.Now()

	for i := 0; i < iters; i++ {
		buf := zest.Alloc(256)
		_, _ = buf.WriteString("hello zest escaping payload")
		consumeBytes(buf.Bytes())
		zest.Free(buf)
	}

	zestDur := time.Since(t0)
	runtime.ReadMemStats(&m1)
	zestAllocs := m1.Mallocs - m0.Mallocs
	zestBytes := m1.TotalAlloc - m0.TotalAlloc

	// 2. Standard escaping slice (256 B)
	runtime.ReadMemStats(&m0)
	t0 = time.Now()

	for i := 0; i < iters; i++ {
		s := make([]byte, 0, 256)
		s = append(s, "hello zest escaping payload"...)
		consumeBytes(s)
	}

	stdDur := time.Since(t0)
	runtime.ReadMemStats(&m1)
	stdAllocs := m1.Mallocs - m0.Mallocs
	stdBytes := m1.TotalAlloc - m0.TotalAlloc

	// 3. Large buffer (1 MB) + io.Copy stream
	const largeIters = 1_000
	payload := bytes.Repeat([]byte("zest-1mb-stream-"), 65536) // ~1 MB
	t0 = time.Now()

	for i := 0; i < largeIters; i++ {
		buf := zest.Alloc(1 << 20)
		_, _ = io.Copy(buf, bytes.NewReader(payload))
		consumeBytes(buf.Bytes())
		zest.Free(buf)
	}
	largeDur := time.Since(t0)

	stats := zest.GetStats()

	fmt.Printf("Zest escape (256B x %d): %v (%.1f ns/op) | allocs: %d | bytes: %d\n",
		iters, zestDur, float64(zestDur.Nanoseconds())/float64(iters), zestAllocs, zestBytes)
	fmt.Printf("Std escape  (256B x %d): %v (%.1f ns/op) | allocs: %d | bytes: %d\n",
		iters, stdDur, float64(stdDur.Nanoseconds())/float64(iters), stdAllocs, stdBytes)
	fmt.Printf("Zest 1MB stream (x %d): %v (%.1f ns/op)\n",
		largeIters, largeDur, float64(largeDur.Nanoseconds())/float64(largeIters))
	fmt.Printf("Zest stats: allocs=%d frees=%d grows=%d\n",
		stats.Allocs, stats.Frees, stats.Grows)
}