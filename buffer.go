package zest

import (
	"encoding/binary"
	"fmt"
	"io"
	"strings"
)

// Buffer wraps a pooled byte slice managed by Zest.
type Buffer struct {
	data []byte
	idx  int // >= 0: bucket index, -2: largePool, -1: unpooled
}

// Bytes returns the underlying slice.
func (b *Buffer) Bytes() []byte {
	if b == nil {
		return nil
	}
	return b.data
}

// Len returns the current length of the buffer.
func (b *Buffer) Len() int {
	if b == nil {
		return 0
	}
	return len(b.data)
}

// Cap returns the current capacity of the buffer.
func (b *Buffer) Cap() int {
	if b == nil {
		return 0
	}
	return cap(b.data)
}

// Available returns remaining writable capacity before growing.
func (b *Buffer) Available() int {
	if b == nil {
		return 0
	}
	return cap(b.data) - len(b.data)
}

// Reset wipes used bytes and sets length to 0 while keeping capacity.
func (b *Buffer) Reset() {
	if b == nil {
		return
	}
	if len(b.data) > 0 {
		clear(b.data)
	}
	b.data = b.data[:0]
}

// Grow ensures the buffer has room for n additional bytes using geometric growth.
func (b *Buffer) Grow(n int) {
	if b == nil || n <= 0 {
		return
	}

	curLen := len(b.data)
	needed := curLen + n
	if needed < curLen {
		if strictMode.Load() {
			panic("zest: integer overflow in Grow")
		}
		return
	}

	curCap := cap(b.data)
	if needed <= curCap {
		return
	}

	target := nextCapacity(curCap, needed)

	if statsEnabled.Load() {
		growCount.Add(1)
	}

	next := Alloc(target)
	next.data = append(next.data, b.data...)

	b.data, next.data = next.data, b.data
	b.idx, next.idx = next.idx, b.idx
	Free(next)
}

func nextCapacity(curCap, needed int) int {
	if curCap <= 0 {
		if needed < (1 << minBits) {
			return 1 << minBits
		}
		return needed
	}

	var grown int
	if curCap < 4096 {
		grown = curCap * 2
	} else {
		grown = curCap + (curCap >> 1) // 1.5x
	}

	if grown < curCap {
		return needed
	}
	if grown < needed {
		return needed
	}
	return grown
}

// Append appends bytes to the buffer, growing through Zest when needed.
func (b *Buffer) Append(p ...byte) {
	if b == nil || len(p) == 0 {
		return
	}
	b.Grow(len(p))
	b.data = append(b.data, p...)
}

// AppendString appends a string directly to the buffer without intermediate allocation.
func (b *Buffer) AppendString(s string) {
	if b == nil || len(s) == 0 {
		return
	}
	b.Grow(len(s))
	b.data = append(b.data, s...)
}

// Write implements io.Writer.
func (b *Buffer) Write(p []byte) (int, error) {
	if b == nil {
		return 0, io.ErrShortWrite
	}
	b.Append(p...)
	return len(p), nil
}

// WriteString implements io.StringWriter.
func (b *Buffer) WriteString(s string) (int, error) {
	if b == nil {
		return 0, io.ErrShortWrite
	}
	b.AppendString(s)
	return len(s), nil
}

// ReadFrom implements io.ReaderFrom.
func (b *Buffer) ReadFrom(r io.Reader) (int64, error) {
	if b == nil || r == nil {
		return 0, nil
	}

	var total int64
	for {
		if b.Available() < 512 {
			b.Grow(4096)
		}
		curLen := len(b.data)
		n, err := r.Read(b.data[curLen:cap(b.data)])
		if n > 0 {
			b.data = b.data[:curLen+n]
			total += int64(n)
		}
		if err == io.EOF {
			return total, nil
		}
		if err != nil {
			return total, err
		}
	}
}

// Clone returns a new Buffer containing a copy of b's data.
func (b *Buffer) Clone() *Buffer {
	if b == nil || len(b.data) == 0 {
		return Alloc(0)
	}
	out := Alloc(len(b.data))
	out.data = append(out.data, b.data...)
	return out
}

// CopyTo appends src into b and returns the number of bytes copied.
func (b *Buffer) CopyTo(src []byte) int {
	if b == nil || len(src) == 0 {
		return 0
	}
	b.Append(src...)
	return len(src)
}

// Slice returns a sub-slice view over [start:end] without allocating.
func (b *Buffer) Slice(start, end int) ([]byte, error) {
	if b == nil {
		return nil, fmt.Errorf("zest: nil buffer")
	}
	if start < 0 || end < start || end > len(b.data) {
		return nil, fmt.Errorf("zest: slice bounds [%d:%d] out of range for len %d", start, end, len(b.data))
	}
	return b.data[start:end], nil
}

// PutUint32 appends a big-endian uint32.
func (b *Buffer) PutUint32(v uint32) {
	if b == nil {
		return
	}
	b.Grow(4)
	off := len(b.data)
	b.data = b.data[:off+4]
	binary.BigEndian.PutUint32(b.data[off:], v)
}

// Uint32At reads a big-endian uint32 at offset.
func (b *Buffer) Uint32At(offset int) (uint32, error) {
	if b == nil || offset < 0 || offset+4 > len(b.data) {
		return 0, io.ErrUnexpectedEOF
	}
	return binary.BigEndian.Uint32(b.data[offset : offset+4]), nil
}

// PutUint64 appends a big-endian uint64.
func (b *Buffer) PutUint64(v uint64) {
	if b == nil {
		return
	}
	b.Grow(8)
	off := len(b.data)
	b.data = b.data[:off+8]
	binary.BigEndian.PutUint64(b.data[off:], v)
}

// Uint64At reads a big-endian uint64 at offset.
func (b *Buffer) Uint64At(offset int) (uint64, error) {
	if b == nil || offset < 0 || offset+8 > len(b.data) {
		return 0, io.ErrUnexpectedEOF
	}
	return binary.BigEndian.Uint64(b.data[offset : offset+8]), nil
}

// String returns a human-readable summary of the buffer.
func (b *Buffer) String() string {
	if b == nil {
		return "zest.Buffer(<nil>)"
	}
	return fmt.Sprintf("zest.Buffer{len=%d, cap=%d, pool=%s}", len(b.data), cap(b.data), b.poolName())
}

// Inspect returns a detailed representation including a safe text preview.
func (b *Buffer) Inspect() string {
	if b == nil {
		return "<nil>"
	}
	preview := string(b.data)
	if len(preview) > 64 {
		preview = preview[:64] + "..."
	}
	return fmt.Sprintf("%s preview=%q", b.String(), preview)
}

// HexDump formats the buffer bytes in hexadecimal + ASCII columns.
func (b *Buffer) HexDump() string {
	if b == nil || len(b.data) == 0 {
		return "(empty)"
	}

	var sb strings.Builder
	for offset := 0; offset < len(b.data); offset += 16 {
		fmt.Fprintf(&sb, "%08x  ", offset)

		end := min(offset+16, len(b.data))
		for i := offset; i < offset+16; i++ {
			if i < end {
				fmt.Fprintf(&sb, "%02x ", b.data[i])
			} else {
				sb.WriteString("   ")
			}
			if i == offset+7 {
				sb.WriteByte(' ')
			}
		}

		sb.WriteString(" |")
		for i := offset; i < end; i++ {
			c := b.data[i]
			if c >= 32 && c <= 126 {
				sb.WriteByte(c)
			} else {
				sb.WriteByte('.')
			}
		}
		sb.WriteString("|\n")
	}
	return strings.TrimSuffix(sb.String(), "\n")
}

func (b *Buffer) poolName() string {
	switch {
	case b.idx >= 0:
		return fmt.Sprintf("bucket[%d]", b.idx)
	case b.idx == -2:
		return "largePool"
	default:
		return "unpooled"
	}
}