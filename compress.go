package zest

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"fmt"
	"io"
	"os"
	"sync"
)

// Algorithm identifies the compression algorithm used for buffer compression.
type Algorithm int

const (
	// AlgoFastDeflate is the default in-memory compression algorithm: raw DEFLATE
	// at BestSpeed with pooled writers/readers, avoiding stream framing overhead.
	AlgoFastDeflate Algorithm = iota
	// AlgoZlib uses zlib framing with BestSpeed.
	AlgoZlib
	// AlgoGzip uses gzip framing with BestSpeed.
	AlgoGzip
)

// DefaultMinCompressBytes is the threshold below which compression is rarely worthwhile.
const DefaultMinCompressBytes = 256

var (
	flateWriterPool = sync.Pool{
		New: func() any {
			w, err := flate.NewWriter(io.Discard, flate.BestSpeed)
			if err != nil {
				panic(err)
			}
			return w
		},
	}
	zlibWriterPool = sync.Pool{
		New: func() any {
			w, err := zlib.NewWriterLevel(io.Discard, zlib.BestSpeed)
			if err != nil {
				panic(err)
			}
			return w
		},
	}
	gzipWriterPool = sync.Pool{
		New: func() any {
			w, err := gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
			if err != nil {
				panic(err)
			}
			return w
		},
	}
	flateReaderPool = sync.Pool{
		New: func() any {
			return flate.NewReader(bytes.NewReader(nil))
		},
	}
)

// CompressOptions configures buffer compression behavior and small-buffer warnings.
type CompressOptions struct {
	Algorithm      Algorithm
	MinCompressLen int
	WarnSmall      bool
	WarnWriter     io.Writer // Defaults to os.Stderr when WarnSmall is true and WarnWriter is nil.
}

// DefaultCompressOptions returns recommended high-speed in-memory compression options.
func DefaultCompressOptions() CompressOptions {
	return CompressOptions{
		Algorithm:      AlgoFastDeflate,
		MinCompressLen: DefaultMinCompressBytes,
		WarnSmall:      true,
		WarnWriter:     os.Stderr,
	}
}

func (o CompressOptions) emitSmallWarning(size int) {
	if !o.WarnSmall {
		return
	}
	minLen := o.MinCompressLen
	if minLen <= 0 {
		minLen = DefaultMinCompressBytes
	}
	if size >= minLen {
		return
	}
	out := o.WarnWriter
	if out == nil {
		out = os.Stderr
	}
	_, _ = fmt.Fprintf(out, "zest warning: buffer size (%d bytes) is below recommended minimum (%d bytes); compression may be ineffective or expand data\n", size, minLen)
}

// Compress compresses b using the default in-memory algorithm (AlgoFastDeflate) and default options.
func (b *Buffer) Compress() (*Buffer, error) {
	return b.CompressWith(DefaultCompressOptions())
}

// CompressWith compresses b using explicit options (algorithm choice and small-buffer warning).
func (b *Buffer) CompressWith(opts CompressOptions) (*Buffer, error) {
	if b == nil || len(b.data) == 0 {
		return Alloc(0), nil
	}

	opts.emitSmallWarning(len(b.data))

	out := Alloc(len(b.data))

	switch opts.Algorithm {
	case AlgoFastDeflate:
		w := flateWriterPool.Get().(*flate.Writer)
		w.Reset(out)
		if _, err := w.Write(b.data); err != nil {
			Free(out)
			flateWriterPool.Put(w)
			return nil, err
		}
		if err := w.Close(); err != nil {
			Free(out)
			flateWriterPool.Put(w)
			return nil, err
		}
		flateWriterPool.Put(w)
		return out, nil

	case AlgoZlib:
		w := zlibWriterPool.Get().(*zlib.Writer)
		w.Reset(out)
		if _, err := w.Write(b.data); err != nil {
			Free(out)
			zlibWriterPool.Put(w)
			return nil, err
		}
		if err := w.Close(); err != nil {
			Free(out)
			zlibWriterPool.Put(w)
			return nil, err
		}
		zlibWriterPool.Put(w)
		return out, nil

	case AlgoGzip:
		w := gzipWriterPool.Get().(*gzip.Writer)
		w.Reset(out)
		if _, err := w.Write(b.data); err != nil {
			Free(out)
			gzipWriterPool.Put(w)
			return nil, err
		}
		if err := w.Close(); err != nil {
			Free(out)
			gzipWriterPool.Put(w)
			return nil, err
		}
		gzipWriterPool.Put(w)
		return out, nil

	default:
		Free(out)
		return nil, fmt.Errorf("zest: unsupported compression algorithm %d", opts.Algorithm)
	}
}

// Decompress decompresses b using the default in-memory algorithm (AlgoFastDeflate).
func (b *Buffer) Decompress() (*Buffer, error) {
	return b.DecompressWith(AlgoFastDeflate)
}

// DecompressWith decompresses b using the specified algorithm.
func (b *Buffer) DecompressWith(algo Algorithm) (*Buffer, error) {
	if b == nil || len(b.data) == 0 {
		return Alloc(0), nil
	}

	out := Alloc(len(b.data) * 2)

	switch algo {
	case AlgoFastDeflate:
		rc := flateReaderPool.Get().(io.ReadCloser)
		if r, ok := rc.(flate.Resetter); ok {
			if err := r.Reset(bytes.NewReader(b.data), nil); err != nil {
				Free(out)
				flateReaderPool.Put(rc)
				return nil, err
			}
		} else {
			_ = rc.Close()
			rc = flate.NewReader(bytes.NewReader(b.data))
		}
		if _, err := io.Copy(out, rc); err != nil {
			_ = rc.Close()
			Free(out)
			return nil, err
		}
		if err := rc.Close(); err != nil {
			Free(out)
			return nil, err
		}
		flateReaderPool.Put(rc)
		return out, nil

	case AlgoZlib:
		r, err := zlib.NewReader(bytes.NewReader(b.data))
		if err != nil {
			Free(out)
			return nil, err
		}
		if _, err := io.Copy(out, r); err != nil {
			_ = r.Close()
			Free(out)
			return nil, err
		}
		if err := r.Close(); err != nil {
			Free(out)
			return nil, err
		}
		return out, nil

	case AlgoGzip:
		r, err := gzip.NewReader(bytes.NewReader(b.data))
		if err != nil {
			Free(out)
			return nil, err
		}
		if _, err := io.Copy(out, r); err != nil {
			_ = r.Close()
			Free(out)
			return nil, err
		}
		if err := r.Close(); err != nil {
			Free(out)
			return nil, err
		}
		return out, nil

	default:
		Free(out)
		return nil, fmt.Errorf("zest: unsupported compression algorithm %d", algo)
	}
}