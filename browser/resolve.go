package browser

import (
	"fmt"
	"os"
	"runtime"
)

const macChrome = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"

// ResolveBrowser takes XHS_BROWSER_BIN, or the official Chrome on macOS. It
// never downloads a browser and never falls back to another one.
func ResolveBrowser() (string, error) {
	path := os.Getenv("XHS_BROWSER_BIN")
	if path == "" && runtime.GOOS == "darwin" {
		path = macChrome
	}
	if path == "" {
		return "", fmt.Errorf("set XHS_BROWSER_BIN to the official Chrome")
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("invalid browser: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return "", fmt.Errorf("%s is not an executable file", path)
	}
	return path, nil
}
