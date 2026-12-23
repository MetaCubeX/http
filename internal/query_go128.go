//go:build go1.28

package internal

import "net/url"

type QueryLimits = url.QueryLimits

func ParseQueryWithLimits(query string, limits QueryLimits) (url.Values, error) {
	return url.ParseQueryWithLimits(query, limits)
}
