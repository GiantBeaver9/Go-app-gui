// Package counter holds the pure-Go state for the demo app.
//
// Keeping the logic free of any GUI imports means it can be unit-tested
// without a display or OpenGL, and reused behind any front end.
package counter

// Counter is a simple integer counter.
type Counter struct {
	value int
}

// New returns a Counter initialised to zero.
func New() *Counter {
	return &Counter{}
}

// Value returns the current count.
func (c *Counter) Value() int {
	return c.value
}

// Increment adds one to the count and returns the new value.
func (c *Counter) Increment() int {
	c.value++
	return c.value
}

// Decrement subtracts one from the count and returns the new value.
func (c *Counter) Decrement() int {
	c.value--
	return c.value
}

// Reset sets the count back to zero and returns it.
func (c *Counter) Reset() int {
	c.value = 0
	return c.value
}
