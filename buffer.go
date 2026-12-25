package zest

import "io"

// Buffer wraps a byte slice managed by Zest.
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

// Grow ensures the buffer has room for n additional bytes.
func (b *Buffer) Grow(n int) {
	if b == nil || n <= 0 {
		return
	}

	needed := len(b.data) + n
	if needed < len(b.data) {
		if strictMode.Load() {
			panic("zest: integer overflow in Grow")
		}
		return
	}

	if needed <= cap(b.data) {
		return
	}

	growCount.Add(1)

	next := Alloc(needed)
	next.data = append(next.data, b.data...)

	oldSlice := b.data
	oldIdx := b.idx

	b.data = next.data
	b.idx = next.idx

	next.data = oldSlice
	next.idx = oldIdx
	Free(next)
}

// Append appends bytes to the buffer, growing it through Zest when needed.
func (b *Buffer) Append(p ...byte) {
	if b == nil || len(p) == 0 {
		return
	}

	b.Grow(len(p))
	b.data = append(b.data, p...)
}

// AppendString appends a string directly to the buffer without []byte conversion.
func (b *Buffer) AppendString(s string) {
	if b == nil || len(s) == 0 {
		return
	}

	b.Grow(len(s))
	b.data = append(b.data, s...)
}

// Write implements io.Writer by appending p to the buffer.
func (b *Buffer) Write(p []byte) (int, error) {
	if b == nil {
		return 0, io.ErrShortWrite
	}
	b.Append(p...)
	return len(p), nil
}

// WriteString implements io.StringWriter by appending s to the buffer.
func (b *Buffer) WriteString(s string) (int, error) {
	if b == nil {
		return 0, io.ErrShortWrite
	}
	b.AppendString(s)
	return len(s), nil
}

// ReadFrom implements io.ReaderFrom by reading from r until EOF.
func (b *Buffer) ReadFrom(r io.Reader) (int64, error) {
	if b == nil || r == nil {
		return 0, nil
	}

	var total int64
	for {
		if cap(b.data)-len(b.data) < 512 {
			b.Grow(4096)
		}
		n, err := r.Read(b.data[len(b.data):cap(b.data)])
		if n > 0 {
			b.data = b.data[:len(b.data)+n]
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

// CopyTo copies src into b, growing b if needed, and returns bytes copied.
func (b *Buffer) CopyTo(src []byte) int {
	if b == nil || len(src) == 0 {
		return 0
	}

	b.Grow(len(src))
	n := copy(b.data[len(b.data):cap(b.data)], src)
	b.data = b.data[:len(b.data)+n]
	return n
}