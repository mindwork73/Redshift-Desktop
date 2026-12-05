//go:build !windows

package systray

// EnsureIcon is a no-op outside Windows (see systray_windows.go).
func EnsureIcon() bool { return false }
