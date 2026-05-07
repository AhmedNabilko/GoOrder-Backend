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

// Circuit Breaker Pattern - Why It's Important:
//
// 1. PREVENTS CASCADE FAILURES:
//    When an external tool (e.g., database, payment gateway, external API) experiences issues,
//    repeated failed attempts can exhaust resources and cause the entire application to slow down
//    or fail. The circuit breaker "trips" to stop sending requests to the failing service.
//
// 2. AUTOMATIC RECOVERY:
//    The breaker transitions through three states:
//    - Closed (normal): Requests pass through, failures are counted
//    - Open (failure): Requests fail immediately, no calls to the failing service
//    - Half-Open (recovery): Limited requests are allowed to test if the service recovered
//
// 3. FAILURE THRESHOLD CONFIG:
//    - toolBreakerFailures (3): Trip after 3 consecutive failures - sensitive to problems
//    - toolBreakerOpenTimeout (10s): Wait 10 seconds before testing recovery
//    - toolBreakerInterval (60s): Reset failure counts after 60 seconds of successful calls
//
// 4. RESOURCE PROTECTION:
//    By limiting requests to 1 at a time (MaxRequests: 1), we prevent overwhelming a struggling
//    service while allowing it time to recover.
//
// 5. AI CHAT CONTEXT:
//    In AI tools, if a database query times out or an external API is slow/unavailable,
//    the circuit breaker ensures the user receives a graceful error response instead of
//    waiting for repeated failures, maintaining a smooth chat experience.
