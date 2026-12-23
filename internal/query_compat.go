// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !go1.28

package internal

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/metacubex/http/internal/godebug"
)

type QueryLimits struct {
	// MaxValueCount controls the maximum number of URL query parameter
	// values that may be parsed.
	//
	// If zero, the limit is the urlmaxqueryparams GODEBUG setting (10000 by default).
	// If negative, parsing always fails.
	MaxValueCount int
}

func ParseQueryWithLimits(query string, limits QueryLimits) (url.Values, error) {
	m := make(url.Values)
	err := parseQuery(m, query, limits.MaxValueCount)
	return m, err
}

var urlmaxqueryparams = godebug.New("urlmaxqueryparams")

// Keep this in sync with net/http/httputil.
const defaultMaxParams = 10000

func urlParamsWithinMax(params, maxValueCount int) bool {
	if maxValueCount != 0 {
		return params <= maxValueCount
	}
	withinDefaultMax := params <= defaultMaxParams
	if urlmaxqueryparams.Value() == "" {
		return withinDefaultMax
	}
	customMax, err := strconv.Atoi(urlmaxqueryparams.Value())
	if err != nil {
		return withinDefaultMax
	}
	withinCustomMax := customMax == 0 || params <= customMax
	return withinCustomMax
}

func parseQuery(m url.Values, query string, maxValueCount int) (err error) {
	if !urlParamsWithinMax(strings.Count(query, "&")+1, maxValueCount) {
		return errors.New("number of URL query parameters exceeded limit")
	}
	for query != "" {
		var key string
		key, query, _ = strings.Cut(query, "&")
		if strings.Contains(key, ";") {
			err = fmt.Errorf("invalid semicolon separator in query")
			continue
		}
		if key == "" {
			continue
		}
		key, value, _ := strings.Cut(key, "=")
		key, err1 := url.QueryUnescape(key)
		if err1 != nil {
			if err == nil {
				err = err1
			}
			continue
		}
		value, err1 = url.QueryUnescape(value)
		if err1 != nil {
			if err == nil {
				err = err1
			}
			continue
		}
		m[key] = append(m[key], value)
	}
	return err
}
