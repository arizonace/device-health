package util

import "time"

// Clock serves as the interface for the time-providing function used throughout the app.
type Clock func() time.Time

// NowUTC is the default time provider for the app.
// Returns the current time in UTC
func NowUTC() time.Time { return time.Now().UTC() }
