package ratelimit

import "time"

// WindowConfig defines one rate limit window.
type WindowConfig struct {
	Name     string
	Duration time.Duration
	Limit    int64
}

// PaymentAPIWindows defines the default rate limit windows for the payment API.
var PaymentAPIWindows = []WindowConfig{
	{Name: "minute", Duration: time.Minute, Limit: 10},
	{Name: "hour", Duration: time.Hour, Limit: 100},
}

// RateLimitResult is returned by every Allow() call.
type RateLimitResult struct {
	Allowed   bool
	Limit     int64
	Remaining int64
	ResetAt   time.Time
}
