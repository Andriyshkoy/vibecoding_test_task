package services

import "time"

// Clock abstracts time retrieval for testability.
type Clock interface {
	Now() time.Time
}

type realClock struct{}

// Now returns current UTC time.
func (realClock) Now() time.Time {
	return time.Now().UTC()
}

// NewClock supplies default clock.
func NewClock() Clock {
	return realClock{}
}
