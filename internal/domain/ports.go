package domain

import "context"

// NameGenerator is the outbound port for generating business/domain names.
// Implemented by the Namelix HTTP adapter.
type NameGenerator interface {
	Generate(ctx context.Context, req GenerateRequest) (*GenerateResponse, error)
}

// FilterOptions control post-processing of service results on the CLI side.
type FilterOptions struct {
	// AvailableOnly keeps only names with hasDomain=true.
	AvailableOnly bool

	// TLDs further restricts available domains to these extensions (OR match).
	// Empty means no extra TLD filter beyond AvailableOnly.
	TLDs []string

	// Limit caps the number of results after filtering (0 = unlimited).
	Limit int

	// Unique drops duplicate business names (case-insensitive).
	Unique bool

	// MaxNameLength filters names longer than N runes (0 = off). Client-side.
	MaxNameLength int

	// MinNameLength filters names shorter than N runes (0 = off). Client-side.
	MinNameLength int

	// Contains requires the name to contain this substring (case-insensitive).
	Contains string

	// Exclude drops names containing any of these substrings (case-insensitive).
	Exclude []string
}
