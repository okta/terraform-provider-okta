package utils

import (
	"math"
	"regexp"
	"strconv"
	"time"
)

// iso8601DurationRe matches ISO 8601 durations such as P30D, PT168H, P1Y2M,
// P2W or P1DT12H30M. The time designator "T" must be followed by at least one
// component, so "P1DT" is rejected.
var iso8601DurationRe = regexp.MustCompile(`^P(?:(\d+)Y)?(?:(\d+)M)?(?:(\d+)W)?(?:(\d+)D)?(?:T(?:(\d+)H)?(?:(\d+)M)?(?:(\d+(?:\.\d+)?)S)?)?$`)

type iso8601Duration struct {
	months int64         // years*12 + months; no fixed length, compared separately
	fixed  time.Duration // weeks, days, hours, minutes, seconds
}

func parseISO8601Duration(s string) (iso8601Duration, bool) {
	m := iso8601DurationRe.FindStringSubmatch(s)
	if m == nil || s == "P" {
		return iso8601Duration{}, false
	}
	// Reject a dangling time designator ("P1DT", "PT").
	if len(s) > 0 && s[len(s)-1] == 'T' {
		return iso8601Duration{}, false
	}

	num := func(v string) (int64, bool) {
		if v == "" {
			return 0, true
		}
		n, err := strconv.ParseInt(v, 10, 64)
		return n, err == nil
	}

	years, ok1 := num(m[1])
	months, ok2 := num(m[2])
	if !ok1 || !ok2 || years > math.MaxInt64/12 {
		return iso8601Duration{}, false
	}

	var fixed float64
	units := []struct {
		v    string
		unit time.Duration
	}{
		{m[3], 7 * 24 * time.Hour},
		{m[4], 24 * time.Hour},
		{m[5], time.Hour},
		{m[6], time.Minute},
	}
	for _, u := range units {
		n, ok := num(u.v)
		if !ok {
			return iso8601Duration{}, false
		}
		fixed += float64(n) * float64(u.unit)
	}
	if m[7] != "" {
		secs, err := strconv.ParseFloat(m[7], 64)
		if err != nil {
			return iso8601Duration{}, false
		}
		fixed += secs * float64(time.Second)
	}
	// Reject values that cannot be represented as a time.Duration rather than
	// letting them overflow and compare equal to unrelated durations.
	if fixed >= math.MaxInt64 {
		return iso8601Duration{}, false
	}

	return iso8601Duration{months: years*12 + months, fixed: time.Duration(fixed)}, true
}

// SameISO8601Duration reports whether a and b are valid ISO 8601 durations of
// the same length, e.g. "P7D" and "PT168H". Years and months have no fixed
// length, so they only match the same number of months.
func SameISO8601Duration(a, b string) bool {
	da, ok := parseISO8601Duration(a)
	if !ok {
		return false
	}
	db, ok := parseISO8601Duration(b)
	if !ok {
		return false
	}
	return da == db
}

// SameRFC3339Instant reports whether a and b are RFC 3339 timestamps for the
// same instant, e.g. "2026-12-19T00:00:00.00Z" and "2026-12-19T00:00:00Z".
func SameRFC3339Instant(a, b string) bool {
	ta, err := time.Parse(time.RFC3339Nano, a)
	if err != nil {
		return false
	}
	tb, err := time.Parse(time.RFC3339Nano, b)
	if err != nil {
		return false
	}
	return ta.Equal(tb)
}

// PreferPriorExpiry returns prior when it is semantically equal to the value
// returned by the API, otherwise api. Okta normalizes grace period expiry
// values (durations to hours, e.g. P7D -> PT168H, and timestamps to second
// precision, e.g. ...00.00Z -> ...00Z), so keeping the configured form avoids
// "Provider produced inconsistent result after apply" and perpetual diffs.
func PreferPriorExpiry(prior, api string) string {
	if prior == "" || prior == api {
		return api
	}
	if SameISO8601Duration(prior, api) || SameRFC3339Instant(prior, api) {
		return prior
	}
	return api
}
