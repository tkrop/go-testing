package test_test

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/tkrop/go-testing/test"
)

type newClockParams struct {
	expectLocation *time.Location
}

var newClockTestCases = map[string]newClockParams{
	"uses local time": {
		expectLocation: time.Now().Location(),
	},
}

func TestNewClock(t *testing.T) {
	test.Map(t, newClockTestCases).
		Run(func(t test.Test, param newClockParams) {
			// Given
			before := time.Now()
			clock := test.NewClock()

			// When
			actual := clock.Now()
			after := time.Now()

			// Then
			assert.False(t, actual.Before(before))
			assert.False(t, actual.After(after))
			assert.Same(t, param.expectLocation, actual.Location())
		})
}

type newFixClockParams struct {
	now       time.Time
	expectNow time.Time
}

var newFixClockTestCases = map[string]newFixClockParams{
	"unix time": {
		now:       time.Unix(0, 0),
		expectNow: time.Unix(0, 0),
	},
	"time with location": {
		now: time.Date(
			2025, time.January, 2, 3, 4, 5, 6,
			time.FixedZone("offset", 2*60*60),
		),
		expectNow: time.Date(
			2025, time.January, 2, 3, 4, 5, 6,
			time.FixedZone("offset", 2*60*60),
		),
	},
}

func TestNewFixClock(t *testing.T) {
	test.Map(t, newFixClockTestCases).
		Run(func(t test.Test, param newFixClockParams) {
			// Given
			clock := test.NewFixClock(param.now)

			// When
			actual := clock.Now()

			// Then
			assert.Equal(t, param.expectNow, actual)
		})
}

type mutableClockParams struct {
	clock  *test.MutableClock
	add    []time.Duration
	expect time.Time
}

var mutableClockNow = time.Now()

var mutableClockTestCases = map[string]mutableClockParams{
	// Initialization.
	"zero-value clock": {
		clock:  &test.MutableClock{},
		expect: time.Time{},
	},
	"initial time": {
		clock:  test.NewMutableClock(time.Unix(0, 0)),
		expect: time.Unix(0, 0),
	},
	"strips monotonic time and preserves location": {
		clock:  test.NewMutableClock(mutableClockNow),
		expect: mutableClockNow.Round(0),
	},

	// Additions.
	"advances zero-value clock": {
		clock:  &test.MutableClock{},
		add:    []time.Duration{time.Hour},
		expect: time.Time{}.Add(time.Hour),
	},
	"advances time": {
		clock:  test.NewMutableClock(time.Unix(0, 0)),
		add:    []time.Duration{time.Hour},
		expect: time.Unix(3600, 0),
	},
	"applies multiple adjustments": {
		clock: test.NewMutableClock(time.Unix(0, 0)),
		add: []time.Duration{
			time.Hour,
			-30 * time.Minute,
		},
		expect: time.Unix(1800, 0),
	},
}

func TestMutableClock(t *testing.T) {
	test.Map(t, mutableClockTestCases).
		Run(func(t test.Test, param mutableClockParams) {
			// Given
			clock := param.clock

			// When
			for _, duration := range param.add {
				clock.Add(duration)
			}
			actual := clock.Now()

			// Then
			assert.Equal(t, param.expect, actual)
		})
}

type seqClockParams struct {
	times     []time.Time
	calls     int
	expect    []time.Time
	zeroValue bool
}

var seqClockTestCases = map[string]seqClockParams{
	"zero-value clock": {
		calls:     2,
		expect:    []time.Time{{}, {}},
		zeroValue: true,
	},
	"empty sequence": {
		calls:  2,
		expect: []time.Time{{}, {}},
	},
	"returns sequence": {
		times: []time.Time{
			time.Unix(1, 0),
			time.Unix(2, 0),
		},
		calls: 2,
		expect: []time.Time{
			time.Unix(1, 0),
			time.Unix(2, 0),
		},
	},
	"repeats last time": {
		times: []time.Time{
			time.Unix(1, 0),
			time.Unix(2, 0),
		},
		calls: 4,
		expect: []time.Time{
			time.Unix(1, 0),
			time.Unix(2, 0),
			time.Unix(2, 0),
			time.Unix(2, 0),
		},
	},
}

func TestSeqClock(t *testing.T) {
	test.Map(t, seqClockTestCases).
		Run(func(t test.Test, param seqClockParams) {
			// Given
			clock := test.NewSeqClock(param.times...)
			if param.zeroValue {
				clock = &test.SeqClock{}
			}
			actual := make([]time.Time, param.calls)

			// When
			for index := range param.calls {
				actual[index] = clock.Now()
			}

			// Then
			assert.Equal(t, param.expect, actual)
		})
}

type seqClockConcurrentParams struct {
	calls int
}

var seqClockConcurrentTestCases = map[string]seqClockConcurrentParams{
	"consumes each time once": {
		calls: 64,
	},
}

func TestSeqClockConcurrentNow(t *testing.T) {
	test.Map(t, seqClockConcurrentTestCases).
		Run(func(t test.Test, param seqClockConcurrentParams) {
			// Given
			times := make([]time.Time, param.calls)
			for index := range times {
				times[index] = time.Unix(int64(index), 0)
			}
			clock := test.NewSeqClock(times...)
			actual := make(chan time.Time, param.calls)
			var wait sync.WaitGroup
			wait.Add(param.calls)

			// When
			for range param.calls {
				go func() {
					defer wait.Done()
					actual <- clock.Now()
				}()
			}
			wait.Wait()
			close(actual)

			results := make([]time.Time, 0, param.calls)
			for result := range actual {
				results = append(results, result)
			}

			// Then
			assert.ElementsMatch(t, times, results)
			assert.Equal(t, times[len(times)-1], clock.Now())
		})
}
