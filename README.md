# Zest

[![Go Version](https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square)](https://opensource.org/licenses/MIT)
[![Status](https://img.shields.io/badge/status-prototype-orange?style=flat-square)](#)

**Zest** is a lightweight Go library for allocating and recycling buffers (`*Buffer`) using power-of-two size classes (`sync.Pool`) and a dedicated large buffer pool (`1 MB` to `4 MB`), designed to reduce Garbage Collector (GC) pressure when buffers escape to the heap.

## Features

* **Bucketed allocation (`Alloc`):** power-of-two size classes from `64` bytes (`2^6`) up to `1 MB` (`2^20`), plus a dedicated pool for large buffers up to `4 MB`.
* **Safe deallocation (`Free`):** capacity validation, optional memory wiping (`SetWipeOnFree`), and strict mode (`SetStrict`) to catch invalid capacities.
* **`*Buffer` operations:** `Append`, `AppendString`, `Grow`, `Reset`, `Clone`, `CopyTo`, `Write` (`io.Writer`), `WriteString` (`io.StringWriter`), and `ReadFrom` (`io.ReaderFrom`).
* **Lightweight metrics:** atomic counters accessible via `GetStats()` and `ResetStats()`.

## Usage

### Allocate, Write, and Free

```go
package main

import (
	"fmt"
	"zest"
)

func main() {
	buf := zest.Alloc(128)
	buf.AppendString("hello ")
	buf.Append([]byte("zest")...)
	buf.Grow(256)

	fmt.Println(string(buf.Bytes()), "len:", buf.Len(), "cap:", buf.Cap())

	zest.Free(buf)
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
zest.SetWipeOnFree(false) // Skip clearing bytes on Free when data is non-sensitive
zest.SetStrict(true)      // Panic on invalid capacity or integer overflow

stats := zest.GetStats()
fmt.Printf("Allocs: %d | Frees: %d | Grows: %d\n", stats.Allocs, stats.Frees, stats.Grows)
```

> **Lifecycle rule:** do not read from or write to a `*Buffer` (or the slice returned by `buf.Bytes()`) after calling `zest.Free(buf)`, as the underlying memory may be reused by another goroutine.

## Benchmarks

Results obtained by running `go run ./cmd/benchmark.go` where buffers escape to the heap (`SetWipeOnFree(false)`). Performance may vary depending on the hardware and GC load.

| Scenario | Iterations | Total Duration | Avg Time (`ns/op`) | Allocations (`allocs`) | Bytes Allocated |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **Zest escape (256 B)** | 100,000 | `4.77 ms` | `47.7 ns/op` | `4` | `808 B` |
| **Std slice escape (256 B)** | 100,000 | `12.32 ms` | `123.2 ns/op` | `100,023` | `25,609,736 B` |
| **Zest 1 MB stream (`io.Copy`)** | 1,000 | `57.81 ms` | `57807.1 ns/op` | — | — |

## License

This project is distributed under the **MIT License**.