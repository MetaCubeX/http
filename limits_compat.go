// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !go1.28

package http

import "mime/multipart"

// MultipartFormLimits sets limits on the size of parsed multipart forms.
// Before Go 1.28, mime/multipart only accepts MaxFileMemory.
// The other fields are ignored.
type MultipartFormLimits struct {
	MaxMemory           int64
	MaxFileMemory       int64
	MaxFileDisk         int64
	MaxPartCount        int
	MaxHeaderValueCount int
}

func readFormWithLimits(r *multipart.Reader, limits MultipartFormLimits) (*multipart.Form, error) {
	n := limits.MaxFileMemory
	if n == 0 {
		n = 32 << 20
	}
	if n < 0 {
		n = 0
	}
	return r.ReadForm(n)
}
