package contentruntime

import "time"

// nowSecond is the current UTC time truncated to the second: the precision the
// API has always exposed for completions, activity and attempts (RFC 3339).
func nowSecond() time.Time {
	return time.Now().UTC().Truncate(time.Second)
}

// formatTime renders a stored timestamp as RFC 3339 in UTC, the API format.
func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}
