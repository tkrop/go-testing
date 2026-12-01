package test

import (
	"sync/atomic"
	"time"
)

// Clock simple interface for abstracting and mocking time methods.
type Clock interface {
	// Now returns the current local time. If the time is used for comparison,
	// make sure that the monotonic clock reading and the locale have been
	// stripped from the returned value by calling `Round(0)`.
	Now() time.Time
}

// Default clock structure using standard `time` functions.
type clock struct{}

// NewClock creates a new clock reading the out the current local time from the
// system clock.
func NewClock() Clock {
	return &clock{}
}

// Now returns the current local time. If the time is used for comparison,
// make sure that the monotonic clock reading and the locale have been
// stripped by calling `Round(0)`.
func (*clock) Now() time.Time {
	return time.Now()
}

// A fixed time clock.
type fixclock struct {
	now time.Time
}

// NewFixClock creates a new fixed clock with given fix local current time for
// testing.
func NewFixClock(now time.Time) Clock {
	return &fixclock{now: now.Round(0)}
}

// Now returns a single fixed local current time.
func (c fixclock) Now() time.Time {
	return c.now
}

// MutableClock is a clock whose current time can be advanced.
type MutableClock struct {
	now atomic.Pointer[time.Time]
}

// NewMutableClock creates a mutable clock initialized to the given time.
func NewMutableClock(now time.Time) *MutableClock {
	clock := &MutableClock{}
	now = now.Round(0)
	clock.now.Store(&now)

	return clock
}

// Now returns the mutable clock's current local time.
func (c *MutableClock) Now() time.Time {
	if now := c.now.Load(); now != nil {
		return *now
	}

	now := time.Time{}
	c.now.CompareAndSwap(nil, &now)

	return *c.now.Load()
}

// Add advances the mutable clock by the given duration.
func (c *MutableClock) Add(duration time.Duration) {
	for {
		current := c.now.Load()
		var now time.Time
		if current != nil {
			now = *current
		}

		next := now.Add(duration)
		if c.now.CompareAndSwap(current, &next) {
			return
		}
	}
}

// SeqClock is a clock implementation that returns a sequence of predefined times.
type SeqClock struct {
	times atomic.Pointer[[]time.Time]
}

// NewSeqClock creates a new sequence clock with the given times.
func NewSeqClock(times ...time.Time) *SeqClock {
	clock := &SeqClock{}
	times = append([]time.Time(nil), times...)
	clock.times.Store(&times)

	return clock
}

// Now returns the next time in the sequence or the current time if the
// sequence is empty.
func (clock *SeqClock) Now() time.Time {
	for {
		current := clock.times.Load()
		if current == nil {
			return time.Time{}
		}

		times := *current
		if len(times) == 0 {
			return time.Time{}
		} else if len(times) == 1 {
			return times[0]
		}

		next := times[1:]
		if clock.times.CompareAndSwap(current, &next) {
			return times[0]
		}
	}
}
