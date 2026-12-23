//go:build go1.28

package internal

import "net/url"

type QueryLimits = url.QueryLimits

func ParseQueryWithLimits(query string, limits QueryLimits) (url.Values, error) {
	// With a zero limit net/url also reads the main module's compatibility
	// defaults, which disable the limit for modules targeting Go < 1.24.
	if limits.MaxValueCount == 0 && URLMaxQueryParams.Value() == "" {
		limits.MaxValueCount = DefaultMaxQueryParams
	}
	return url.ParseQueryWithLimits(query, limits)
}
