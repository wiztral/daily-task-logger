package tui

import (
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
)

// browserCommand returns the program and arguments that open rawURL in the
// default browser on goos. The URL is always passed as a single argv element
// and no shell is involved, so characters like '&' cannot inject commands.
// Only http, https and mailto URLs are accepted.
func browserCommand(goos, rawURL string) (string, []string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", nil, fmt.Errorf("invalid link %q: %w", rawURL, err)
	}
	switch u.Scheme {
	case "http", "https":
		if u.Host == "" {
			return "", nil, fmt.Errorf("invalid link %q: missing host", rawURL)
		}
	case "mailto":
	default:
		return "", nil, fmt.Errorf("refusing to open link %q: only http, https and mailto links are supported", rawURL)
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
