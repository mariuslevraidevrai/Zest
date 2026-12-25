package main

import (
	"fmt"
	"strings"
	"zest"
)

func main() {
	// Global configuration: strict checks + zeroing on free
	zest.SetStrict(true)
	zest.SetWipeOnFree(true)
	zest.ResetStats()

	// 1. Allocate and write binary values (uint32 / uint64) + text
	buf := zest.Alloc(32)
	defer zest.Free(buf)

	buf.PutUint32(0xDEADBEEF)
	buf.PutUint64(123456789012345)
	buf.AppendString("zest-payload-2026")

	// Read typed values at known offsets
	magic, err := buf.Uint32At(0)
	if err != nil {
		panic(err)
	}
	id, err := buf.Uint64At(4)
	if err != nil {
		panic(err)
	}
	payload, err := buf.Slice(12, buf.Len())
	if err != nil {
		panic(err)
	}

	fmt.Printf("Magic: 0x%X | ID: %d | Payload: %q\n", magic, id, string(payload))

	// 2. HexDump view (hexadecimal + ASCII)
	fmt.Println("\nBuffer HexDump:")
	fmt.Println(buf.HexDump())

	// 3. Automatic growth when reading from an io.Reader
	streamBuf := zest.Alloc(64)
	defer zest.Free(streamBuf)

	reader := strings.NewReader(strings.Repeat("ZEST-", 40))
	n, err := streamBuf.ReadFrom(reader)
	if err != nil {
		panic(err)
	}
	fmt.Printf("\nReadFrom: %d bytes read | %s\n", n, streamBuf.String())

	// 4. Independent clone and copy
	clone := streamBuf.Clone()
	defer zest.Free(clone)

	clone.CopyTo([]byte(" [CLONE]"))
	fmt.Println("Clone   :", clone.Inspect())

	// 5. Final stats
	stats := zest.GetStats()
	fmt.Printf("\nFinal stats -> Allocs=%d Frees=%d Grows=%d\n", stats.Allocs, stats.Frees, stats.Grows)
}