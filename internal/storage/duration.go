package storage

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// maxDurationMinutes bounds parsed durations so arithmetic on them cannot
// overflow (100 years is far beyond any realistic task).
const maxDurationMinutes = 100 * 365 * 24 * 60

// unitMinutes maps the accepted unit spellings to their length in minutes.
var unitMinutes = map[string]int{
	"":        1, // a bare number means minutes
	"m":       1,
	"min":     1,
	"mins":    1,
	"minute":  1,
	"minutes": 1,
	"h":       60,
	"hr":      60,
	"hrs":     60,
	"hour":    60,
	"hours":   60,
}

// ParseDuration parses an unsigned duration such as "1h 20m", "1h20m",
// "90m", "2h", "10min", "1hr" or "45" (a bare number is minutes) and returns
// it in minutes. Matching is case-insensitive and surrounding whitespace is
// ignored. It accepts everything FormatMinutes writes. Signs are not part of
// a duration: callers that support relative input strip one "+" or "-"
// themselves, so "+-5m" is rejected.
func ParseDuration(s string) (int, error) {
	in := strings.ToLower(strings.TrimSpace(s))
	if in == "" {
		return 0, fmt.Errorf("empty duration")
	}

	total := 0
	rest := in
	for rest != "" {
		digits := strings.IndexFunc(rest, func(r rune) bool { return r < '0' || r > '9' })
		if digits == -1 {
			digits = len(rest)
		}
		if digits == 0 {
			return 0, fmt.Errorf("invalid duration %q: expected a number at %q", s, rest)
		}
		n, err := strconv.Atoi(rest[:digits])
		if err != nil {
			return 0, fmt.Errorf("invalid duration %q: number too large", s)
		}
		rest = strings.TrimLeftFunc(rest[digits:], unicode.IsSpace)

		letters := strings.IndexFunc(rest, func(r rune) bool { return r < 'a' || r > 'z' })
		if letters == -1 {
			letters = len(rest)
		}
		unit := rest[:letters]
		mult, ok := unitMinutes[unit]
		if !ok {
			return 0, fmt.Errorf("invalid duration %q: unknown unit %q", s, unit)
		}
		rest = strings.TrimLeftFunc(rest[letters:], unicode.IsSpace)

		if n > maxDurationMinutes/mult {
			return 0, fmt.Errorf("invalid duration %q: too large", s)
		}
		total += n * mult
		if total > maxDurationMinutes {
			return 0, fmt.Errorf("invalid duration %q: too large", s)
		}
	}
	return total, nil
}
