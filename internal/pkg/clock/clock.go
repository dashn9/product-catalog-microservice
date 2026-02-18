package clock

import "time"

// Clock abstracts time so it can be controlled in tests.
type Clock interface {
	Now() time.Time
}

type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now().UTC() }

// StaticClock returns a fixed time; useful in tests.
type StaticClock struct{ T time.Time }

func (s StaticClock) Now() time.Time { return s.T }
