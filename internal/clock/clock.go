package clock

import "time"

type Clock interface{ Now() time.Time }
type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now().UTC() }

type FixedClock struct{ Value time.Time }

func (c FixedClock) Now() time.Time               { return c.Value }
func NewFixed(value time.Time) FixedClock         { return FixedClock{Value: value.UTC()} }
func Since(c Clock, then time.Time) time.Duration { return c.Now().Sub(then) }
func Within(c Clock, then time.Time, window time.Duration) bool {
	age := Since(c, then)
	return age >= 0 && age <= window
}
