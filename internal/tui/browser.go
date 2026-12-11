package tui

import (
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
)

// browserCommand returns the program and arguments that open rawURL in the
// default browser on goos. The URL is always passed as a single argv element
// and no shell is involved, so characters like '&' cannot inject commands.
// Only URLs accepted by validateURL are opened.
func browserCommand(goos, rawURL string) (string, []string, error) {
	if err := validateURL(rawURL); err != nil {
		return "", nil, err
	}
	switch goos {
	case "windows":
		return "rundll32", []string{"url.dll,FileProtocolHandler", rawURL}, nil
	case "darwin":
		return "open", []string{rawURL}, nil
	default:
		return "xdg-open", []string{rawURL}, nil
	}
}

// validateURL reports whether rawURL is a link the app can open: an http or
// https URL with a host, or a mailto URL.
func validateURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid link %q: %w", rawURL, err)
	}
	switch u.Scheme {
	case "http", "https":
		if u.Host == "" {
			return fmt.Errorf("invalid link %q: missing host", rawURL)
		}
	case "mailto":
	default:
		return fmt.Errorf("unsupported link %q: only http, https and mailto links are supported", rawURL)
	}
	return nil
}

// normalizeURL trims rawURL, prepends "https://" when it has no scheme (so a
// bare host like "example.com/x" is accepted) and validates the result with
// validateURL.
func normalizeURL(rawURL string) (string, error) {
	s := strings.TrimSpace(rawURL)
	if !strings.Contains(s, "://") && !strings.HasPrefix(strings.ToLower(s), "mailto:") {
		s = "https://" + s
	}
	if err := validateURL(s); err != nil {
		return "", err
	}
	return s, nil
}

// openURL opens rawURL in the default browser without blocking. The child
// process is reaped in the background.
func openURL(rawURL string) error {
	name, args, err := browserCommand(runtime.GOOS, rawURL)
	if err != nil {
		return err
	}
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("opening link: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
