package counter

import "testing"

func TestCounter(t *testing.T) {
	c := New()
	if got := c.Value(); got != 0 {
		t.Fatalf("new counter Value() = %d, want 0", got)
	}

	if got := c.Increment(); got != 1 {
		t.Fatalf("Increment() = %d, want 1", got)
	}
	if got := c.Increment(); got != 2 {
		t.Fatalf("Increment() = %d, want 2", got)
	}

	if got := c.Decrement(); got != 1 {
		t.Fatalf("Decrement() = %d, want 1", got)
	}

	if got := c.Reset(); got != 0 {
		t.Fatalf("Reset() = %d, want 0", got)
	}

	// Counter is allowed to go negative.
	if got := c.Decrement(); got != -1 {
		t.Fatalf("Decrement() below zero = %d, want -1", got)
	}
	if got := c.Value(); got != -1 {
		t.Fatalf("Value() = %d, want -1", got)
	}
}
