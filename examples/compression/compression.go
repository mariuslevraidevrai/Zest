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
	fmt.Printf("Decompressed: %d bytes (match=%v)\n\n", decomp.Len(), string(decomp.Bytes()) == string(buf.Bytes()))

	for _, entry := range []struct {
		name string
		algo zest.Algorithm
	}{
		{"AlgoFastDeflate", zest.AlgoFastDeflate},
		{"AlgoZlib", zest.AlgoZlib},
		{"AlgoGzip", zest.AlgoGzip},
	} {
		opts := zest.DefaultCompressOptions()
		opts.Algorithm = entry.algo
		opts.WarnSmall = false

		c, err := buf.CompressWith(opts)
		if err != nil {
			panic(err)
		}
		fmt.Printf("%-16s -> %d bytes\n", entry.name, c.Len())
		zest.Free(c)
	}

	fmt.Println("\nSmall buffer warning demo:")
	small := zest.Alloc(64)
	defer zest.Free(small)
	small.AppendString("tiny payload")

	smallComp, err := small.Compress()
	if err != nil {
		panic(err)
	}
	defer zest.Free(smallComp)

	fmt.Printf("Small original: %d bytes -> compressed: %d bytes\n", small.Len(), smallComp.Len())
}