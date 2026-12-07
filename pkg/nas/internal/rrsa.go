package internal

import (
	"fmt"
	"time"
)

// MinRRSALifetime is the shortest DurationSeconds AssumeRoleWithOIDC accepts,
// the only bound a lifetime is checked against. The upper bound depends on the
// role's MaxSessionDuration, and on whitelists that lift it, so it is left to
// the endpoint to enforce.
const MinRRSALifetime = 15 * time.Minute

// ParseRRSALifetime parses a credential lifetime, given as a Go duration such as
// 15m, for a setting the caller names in its own error message.
func ParseRRSALifetime(v string) (time.Duration, error) {
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("not a duration such as 15m: %w", err)
	}
	if d < MinRRSALifetime {
		return 0, fmt.Errorf("shorter than %v, the minimum AssumeRoleWithOIDC accepts", MinRRSALifetime)
	}
	return d, nil
}
