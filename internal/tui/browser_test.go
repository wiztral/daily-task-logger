package tui

import (
	"reflect"
	"testing"
)

func TestBrowserCommandPerOS(t *testing.T) {
	const link = "https://example.com/a?x=1&y=2&calc.exe"
	tests := []struct {
		goos string
		name string
		args []string
	}{
		{"windows", "rundll32", []string{"url.dll,FileProtocolHandler", link}},
		{"darwin", "open", []string{link}},
		{"linux", "xdg-open", []string{link}},
		{"freebsd", "xdg-open", []string{link}},
	}
	for _, tt := range tests {
		name, args, err := browserCommand(tt.goos, link)
		if err != nil {
			t.Fatalf("%s: unexpected error: %v", tt.goos, err)
		}
		if name != tt.name || !reflect.DeepEqual(args, tt.args) {
			t.Errorf("%s: got %s %q, want %s %q", tt.goos, name, args, tt.name, tt.args)
		}
		for _, shell := range []string{"cmd", "cmd.exe", "sh", "bash", "powershell"} {
			if name == shell {
				t.Errorf("%s: command must not be a shell, got %s", tt.goos, name)
			}
		}
		if args[len(args)-1] != link {
			t.Errorf("%s: URL must be a single argv element, got %q", tt.goos, args)
		}
	}
}

func TestBrowserCommandAcceptsSchemes(t *testing.T) {
	for _, u := range []string{"http://example.com", "https://example.com/x", "mailto:a@example.com"} {
		if _, _, err := browserCommand("linux", u); err != nil {
			t.Errorf("%q: unexpected error: %v", u, err)
		}
	}
}

func TestBrowserCommandRejectsOtherSchemes(t *testing.T) {
	for _, u := range []string{
		"file:///etc/passwd",
		"javascript:alert(1)",
		"C:\\Windows\\System32\\calc.exe",
		"calc.exe",
		"example.com",
		"ftp://example.com",
		"https://",
		"",
	} {
		if _, _, err := browserCommand("windows", u); err == nil {
			t.Errorf("%q: expected error", u)
		}
	}
}
