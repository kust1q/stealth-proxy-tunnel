package pool

import "sync"

// BufferSize defines the standard buffer size for IO proxying.
const BufferSize = 32 * 1024

var bufferPool = sync.Pool{
	New: func() any {
		b := make([]byte, BufferSize)
		return &b
	},
}

// Get retrieves a byte slice from the internal pool.
func Get() *[]byte {
	return bufferPool.Get().(*[]byte)
}

// Put restores a byte slice back to the pool.
func Put(b *[]byte) {
	if b != nil && cap(*b) == BufferSize {
		*b = (*b)[:BufferSize]
		bufferPool.Put(b)
	}
}
