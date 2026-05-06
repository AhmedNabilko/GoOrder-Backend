package tools

import (
	"time"

	"github.com/sony/gobreaker"
)

const (
	toolBreakerFailures    = 3
	toolBreakerOpenTimeout = 10 * time.Second
	toolBreakerInterval    = 60 * time.Second
)

func newToolBreaker(name string) *gobreaker.CircuitBreaker {
	settings := gobreaker.Settings{
		Name:        name,
		MaxRequests: 1,
		Interval:    toolBreakerInterval,
		Timeout:     toolBreakerOpenTimeout,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= toolBreakerFailures
		},
	}
	return gobreaker.NewCircuitBreaker(settings)
}

func executeWithBreaker[T any](cb *gobreaker.CircuitBreaker, fn func() (T, error)) (T, error) {
	var zero T
	raw, err := cb.Execute(func() (interface{}, error) {
		return fn()
	})
	if err != nil {
		return zero, err
	}
	return raw.(T), nil
}
