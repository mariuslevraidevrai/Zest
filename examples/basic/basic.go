package main

import (
	"fmt"
	"zest"
)

func main() {
	buf := zest.Alloc(64)
	buf.Append([]byte("hello ")...)
	buf.Append([]byte("zest object methods!")...)

	clone := buf.Clone()
	fmt.Println("buf:", string(buf.Bytes()), "len:", buf.Len(), "cap:", buf.Cap())
	fmt.Println("clone:", string(clone.Bytes()), "len:", clone.Len(), "cap:", clone.Cap())

	buf.Reset()
	fmt.Println("after reset len:", buf.Len(), "cap:", buf.Cap())

	zest.Free(buf)
	zest.Free(clone)
}