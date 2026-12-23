package internal

import "github.com/metacubex/http/internal/godebug"

// Keep the query parser and reverse proxy in sync with Go 1.28 net/url.
const DefaultMaxQueryParams = 10000

var URLMaxQueryParams = godebug.New("urlmaxqueryparams")
