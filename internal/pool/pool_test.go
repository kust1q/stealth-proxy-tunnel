package pool

import "testing"

func TestPoolGetPut(t *testing.T) {
	b := Get()
	if b == nil {
		t.Fatal("Get() returned nil")
	}
	if len(*b) != BufferSize {
		t.Errorf("Expected length %d, got %d", BufferSize, len(*b))
	}
	if cap(*b) != BufferSize {
		t.Errorf("Expected capacity %d, got %d", BufferSize, cap(*b))
	}

	// modify and put back
	(*b)[0] = 1
	Put(b)

	b2 := Get()
	if b2 == nil {
		t.Fatal("Get() returned nil on second call")
	}
	if len(*b2) != BufferSize {
		t.Errorf("Expected length %d, got %d", BufferSize, len(*b2))
	}
}
