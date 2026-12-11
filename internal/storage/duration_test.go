package storage

import "testing"

func TestParseDuration(t *testing.T) {
	tests := []struct {
		in      string
		want    int
		wantErr bool
	}{
		{"0m", 0, false},
		{"45m", 45, false},
		{"1h", 60, false},
		{"1h 20m", 80, false},
		{"1h20m", 80, false},
		{"90m", 90, false},
		{"2h", 120, false},
		{"10min", 10, false},
		{"10mins", 10, false},
		{"5 minutes", 5, false},
		{"1minute", 1, false},
		{"1hr", 60, false},
		{"2hrs", 120, false},
		{"1 hour 30 min", 90, false},
		{"3hours", 180, false},
		{"45", 45, false},
		{"  1H 5M  ", 65, false},
		{"1HR15MINS", 75, false},

		{"", 0, true},
		{"   ", 0, true},
		{"abc", 0, true},
		{"h", 0, true},
		{"1x", 0, true},
		{"1h xyz", 0, true},
		{"+5m", 0, true},
		{"-5m", 0, true},
		{"+-5m", 0, true},
		{"5m-", 0, true},
		{"1.5h", 0, true},
		{"1h,20m", 0, true},
		{"99999999999999999999m", 0, true},
		{"9999999999h", 0, true},
		// A bare number is only valid on its own; units may not repeat.
		{"1h 30", 0, true},
		{"10 20", 0, true},
		{"1h 2 0", 0, true},
		{"30 1h", 0, true},
		{"1h 1h", 0, true},
		{"1h 1hr", 0, true},
		{"5m 10min", 0, true},
	}
	for _, tt := range tests {
		got, err := ParseDuration(tt.in)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseDuration(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			continue
		}
		if !tt.wantErr && got != tt.want {
			t.Errorf("ParseDuration(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestParseDurationRoundTripsFormatMinutes(t *testing.T) {
	for _, m := range []int{0, 1, 45, 59, 60, 61, 80, 120, 1439, 6000} {
		got, err := ParseDuration(FormatMinutes(m))
		if err != nil || got != m {
			t.Errorf("ParseDuration(FormatMinutes(%d)=%q) = %d, %v", m, FormatMinutes(m), got, err)
		}
	}
}
