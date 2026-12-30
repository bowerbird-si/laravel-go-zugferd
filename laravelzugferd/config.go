// Package laravelzugferd registers the invoice service for Laravel for Go.
package laravelzugferd

import "github.com/bowerbird-si/laravel-go-zugferd"

// Config selects the default profile and upload limit for the invoice service.
type Config struct {
	// Profile is used by Service.Builder.
	Profile zugferd.Profile
	// MaxBytes can tighten the reader's 10 MiB input limit.
	MaxBytes int
	// MaxPDFBytes sets the PDF input limit (default 32 MiB, maximum 64 MiB).
	MaxPDFBytes int
}

// DefaultConfig selects EN 16931 and the core XML size limit.
func DefaultConfig() Config {
	return Config{Profile: zugferd.EN16931, MaxBytes: 10 << 20, MaxPDFBytes: 32 << 20}
}
