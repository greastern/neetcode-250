// Package ratelimit is SHIP-301: protect the API from clients that hammer it.
package ratelimit

import (
	"net/http"
	"time"
)

// TokenBucket allows bursts up to Burst requests, refilling at Rate tokens per second.
// It must be safe for concurrent use. Take the clock as a function so tests can fake time.
type TokenBucket struct {
	// TODO: fields (hint: tokens float64, last time.Time, a mutex)
}

// NewTokenBucket starts full (Burst tokens).
func NewTokenBucket(rate float64, burst int, now func() time.Time) *TokenBucket {
	// TODO: implement
	return &TokenBucket{}
}

// Allow takes one token if available.
func (b *TokenBucket) Allow() bool {
	// TODO: implement
	return true
}

// Middleware rejects requests with 429 Too Many Requests (and a Retry-After header) when
// the caller's bucket is empty. Callers are identified by the X-Client-ID header; requests
// without it share the bucket for "anonymous". bucketFor is called once per new client.
func Middleware(bucketFor func(clientID string) *TokenBucket, next http.Handler) http.Handler {
	// TODO: implement
	return next
}
