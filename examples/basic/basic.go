package main

import (
	"fmt"
	"zest"
)

func main() {
	// Reset counters at startup
	zest.ResetStats()

	// Allocate a buffer with at least 64 bytes of capacity
	buf := zest.Alloc(64)
	defer zest.Free(buf) // Always return the buffer to the pool when done

	// Basic writes
	buf.AppendString("Hello ")
	buf.Append('Z', 'e', 's', 't', '!')

	// Summary and inspection output
	fmt.Println("Summary  :", buf.String())
	fmt.Println("Inspect  :", buf.Inspect())
	fmt.Println("Content  :", string(buf.Bytes()))
	fmt.Printf("Len=%d Cap=%d Available=%d\n", buf.Len(), buf.Cap(), buf.Available())

	// Reset length to 0 while keeping capacity
	buf.Reset()
	fmt.Printf("After Reset -> Len=%d Cap=%d\n", buf.Len(), buf.Cap())

	// Global stats
	stats := zest.GetStats()
	fmt.Printf("Stats -> Allocs=%d Frees=%d Grows=%d\n", stats.Allocs, stats.Frees, stats.Grows)
}