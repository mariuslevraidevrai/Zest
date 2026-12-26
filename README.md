# Zest

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square)](https://opensource.org/licenses/MIT)
[![Status](https://img.shields.io/badge/status-v1.1.0-brightgreen?style=flat-square)](#)

**Zest** is a high-performance Go library for allocating and recycling buffers (`*Buffer`) using power-of-two size classes (`sync.Pool`) and a dedicated large buffer pool (`1 MB` to `4 MB`), designed to reduce Garbage Collector (GC) pressure and heap allocations when buffers escape or grow dynamically.

## Features

* **Bucketed allocation (`Alloc`):** power-of-two size classes from `64` bytes (`2^6`) up to `1 MB` (`2^20`), plus a pooled large tier (`largePool`) up to `4 MB` and fallback unpooled allocation above `4 MB`.
* **Safe deallocation (`Free`):** capacity and bucket validation, optional memory wiping (`SetWipeOnFree`), and strict mode (`SetStrict`) to panic on invalid capacities or out-of-range indices.
* **Geometric growth & buffer operations:** `Append`, `AppendString`, `Grow`, `Reset`, `Available`, `Slice` (zero-copy sub-slice view), `Clone`, `CopyTo`, `Write` (`io.Writer`), `WriteString` (`io.StringWriter`), and `ReadFrom` (`io.ReaderFrom`).
* **In-memory compression (v1.1.0):** zero-dependency opt-in compression and decompression (`Compress`, `CompressWith`, `Decompress`, `DecompressWith`) using pooled writers/readers. Supports `AlgoFastDeflate` (default), `AlgoZlib`, and `AlgoGzip`, with built-in small-buffer warnings (`DefaultMinCompressBytes = 256`).
* **Big-endian binary helpers:** `PutUint32`, `Uint32At`, `PutUint64`, and `Uint64At`.
* **Inspection & display:** `String()` (`fmt.Stringer`), `Inspect()` (summary + 64-byte text preview), and `HexDump()` (16-byte hexadecimal + ASCII view).
* **Togglable metrics:** atomic counters (`Allocs`, `Frees`, `Grows`) via `GetStats()` and `ResetStats()`, controllable with `SetStatsEnabled(bool)` (disabled by default on hot paths to avoid atomic contention).

## Usage

### Allocate, Write, Inspect, and Free

```go
package main

import (
	"fmt"
	"zest"
)

func main() {
	buf := zest.Alloc(128)
	defer zest.Free(buf)

	buf.AppendString("hello ")
	buf.Append([]byte("zest")...)
	buf.Grow(256)

	fmt.Println(buf.String())
	fmt.Println(buf.Inspect())
	fmt.Println(string(buf.Bytes()), "len:", buf.Len(), "cap:", buf.Cap(), "avail:", buf.Available())
}
```

### Compression & Decompression (v1.1.0)

```go
package main

import (
	"fmt"
	"strings"
	"zest"
)

func main() {
	buf := zest.Alloc(1024)
	defer zest.Free(buf)

	buf.AppendString(strings.Repeat("zest-compression-example-", 50))

	// Default algorithm: AlgoFastDeflate (raw DEFLATE, BestSpeed)
	comp, err := buf.Compress()
	if err != nil {
		panic(err)
	}
	defer zest.Free(comp)

	decomp, err := comp.Decompress()
	if err != nil {
		panic(err)
	}
	defer zest.Free(decomp)

	ratio := float64(comp.Len()) / float64(buf.Len()) * 100
	fmt.Printf("Original    : %d bytes\n", buf.Len())
	fmt.Printf("Compressed  : %d bytes (%.1f%%)\n", comp.Len(), ratio)
	fmt.Printf("Decompressed: %d bytes (match=%v)\n", decomp.Len(), string(decomp.Bytes()) == string(buf.Bytes()))

	// Custom algorithm & warning options
	opts := zest.DefaultCompressOptions()
	opts.Algorithm = zest.AlgoZlib
	opts.MinCompressLen = 512
	opts.WarnSmall = true

	compZlib, err := buf.CompressWith(opts)
	if err != nil {
		panic(err)
	}
	defer zest.Free(compZlib)
}
```

**Sample compression output (`examples/compression/compression.go`):**

```text
Original    : 1250 bytes
Compressed  : 54 bytes (4.3%)
Decompressed: 1250 bytes (match=true)

AlgoFastDeflate  -> 54 bytes
AlgoZlib         -> 60 bytes
AlgoGzip         -> 72 bytes

Small buffer warning demo:
zest warning: buffer size (12 bytes) is below recommended minimum (256 bytes); compression may be ineffective or expand data
Small original: 12 bytes -> compressed: 22 bytes
```

### Binary Helpers, Zero-Copy Slicing, and `HexDump`

```go
package main

import (
	"fmt"
	"zest"
)

func main() {
	buf := zest.Alloc(64)
	defer zest.Free(buf)

	buf.PutUint32(0xDEADBEEF)
	buf.PutUint64(123456789012345)
	buf.AppendString("zest-payload")

	magic, _ := buf.Uint32At(0)
	id, _ := buf.Uint64At(4)
	payload, _ := buf.Slice(12, buf.Len())

	fmt.Printf("Magic: 0x%X | ID: %d | Payload: %q\n", magic, id, string(payload))
	fmt.Println(buf.HexDump())
}
```

### Working with `io.Writer` and `io.Reader`

```go
package main

import (
	"bytes"
	"fmt"
	"io"
	"zest"
)

func main() {
	buf := zest.Alloc(1024)
	defer zest.Free(buf)

	src := bytes.NewBufferString("streamed data into zest buffer")
	if _, err := io.Copy(buf, src); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println(string(buf.Bytes()))
}
```

### Options and Statistics

```go
zest.SetStatsEnabled(true) // Enable atomic counters when profiling/diagnosing
zest.SetWipeOnFree(false)  // Skip clearing bytes on Free when data is non-sensitive
zest.SetStrict(true)       // Panic on invalid capacity or integer overflow

stats := zest.GetStats()
fmt.Printf("Allocs: %d | Frees: %d | Grows: %d\n", stats.Allocs, stats.Frees, stats.Grows)
```

> **Lifecycle rule:** do not read from or write to a `*Buffer` (or slices returned by `buf.Bytes()` / `buf.Slice(...)`) after calling `zest.Free(buf)`, as the underlying memory may be reused by another goroutine.

## Benchmarks (v1.1.0)

Results on `linux/amd64`:

| Benchmark | Avg Time (`ns/op`) | Bytes Allocated (`B/op`) | Allocations (`allocs/op`) | Notes |
| :--- | :---: | :---: | :---: | :--- |
| **`BenchmarkAllocFree256B-4`** | `32.78 ns/op` | `0 B/op` | `0 allocs/op` | `sync.Pool` alloc/free cycle |
| **`BenchmarkAppendGrow-4`** | `312.8 ns/op` | `0 B/op` | `0 allocs/op` | Geometric growth |
| **`BenchmarkReadFrom1KB-4`** | `152.7 ns/op` | `48 B/op` | `1 alloc/op` | Streaming from `io.Reader` |
| **`BenchmarkParallelAllocFree256B-4`** | `21.11 ns/op` | `0 B/op` | `0 allocs/op` | Concurrent multi-goroutine access |
| **`BenchmarkCompressFastDeflate-4`** | `10995 ns/op` | `11 B/op` | `0 allocs/op` | Default (`AlgoFastDeflate`, `BestSpeed`) |
| **`BenchmarkDecompressFastDeflate-4`** | `5793 ns/op` | `48 B/op` | `1 alloc/op` | Pooled reader decompression |
| **`BenchmarkCompressZlib-4`** | `13596 ns/op` | `0 B/op` | `0 allocs/op` | `zlib` framing (`BestSpeed`) |
| **`BenchmarkDecompressZlib-4`** | `18131 ns/op` | `40734 B/op` | `7 allocs/op` | `zlib` decompression |
| **`BenchmarkCompressGzip-4`** | `11591 ns/op` | `13 B/op` | `0 allocs/op` | `gzip` framing (`BestSpeed`) |
| **`BenchmarkDecompressGzip-4`** | `16216 ns/op` | `41346 B/op` | `6 allocs/op` | `gzip` decompression |

## License

This project is distributed under the **MIT License**.