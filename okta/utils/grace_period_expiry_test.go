package utils

import "testing"

func TestSameISO8601Duration(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"P7D", "PT168H", true},
		{"P30D", "PT720H", true},
		{"P1W", "P7D", true},
		{"P1DT12H", "PT36H", true},
		{"PT90M", "PT1H30M", true},
		{"PT60S", "PT1M", true},
		{"P1Y", "P12M", true},
		{"P1Y", "P365D", false},
		{"P1M", "P30D", false},
		{"P7D", "PT167H", false},
		{"P1DT", "PT24H", false},
		{"PT", "PT0S", false},
		{"P", "P0D", false},
		{"7D", "PT168H", false},
		{"PT9999999999999H", "PT1H", false},
		{"2026-12-19T00:00:00Z", "2026-12-19T00:00:00Z", false},
	}
	for _, c := range cases {
		if got := SameISO8601Duration(c.a, c.b); got != c.want {
			t.Errorf("SameISO8601Duration(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestSameRFC3339Instant(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"2026-12-19T00:00:00.00Z", "2026-12-19T00:00:00Z", true},
		{"2026-12-19T00:00:00.000Z", "2026-12-19T00:00:00Z", true},
		{"2026-12-19T05:30:00+05:30", "2026-12-19T00:00:00Z", true},
		{"2026-12-19T00:00:01Z", "2026-12-19T00:00:00Z", false},
		{"P7D", "PT168H", false},
		{"2026-12-19", "2026-12-19T00:00:00Z", false},
	}
	for _, c := range cases {
		if got := SameRFC3339Instant(c.a, c.b); got != c.want {
			t.Errorf("SameRFC3339Instant(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestPreferPriorExpiry(t *testing.T) {
	cases := []struct {
		name, prior, api, want string
	}{
		{"duration normalized to hours", "P7D", "PT168H", "P7D"},
		{"date-time precision normalized", "2026-12-19T00:00:00.00Z", "2026-12-19T00:00:00Z", "2026-12-19T00:00:00.00Z"},
		{"duration changed", "P7D", "PT24H", "PT24H"},
		{"date-time changed", "2026-12-19T00:00:00Z", "2026-12-20T00:00:00Z", "2026-12-20T00:00:00Z"},
		{"no prior (import)", "", "PT168H", "PT168H"},
		{"identical", "PT168H", "PT168H", "PT168H"},
		{"type switched", "P7D", "2026-12-19T00:00:00Z", "2026-12-19T00:00:00Z"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := PreferPriorExpiry(c.prior, c.api); got != c.want {
				t.Errorf("PreferPriorExpiry(%q, %q) = %q, want %q", c.prior, c.api, got, c.want)
			}
		})
	}
}
