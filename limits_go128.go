//go:build go1.28

package http

import "mime/multipart"

// MultipartFormLimits controls parsing of multipart form bodies.
type MultipartFormLimits = multipart.FormLimits

func readFormWithLimits(r *multipart.Reader, limits MultipartFormLimits) (*multipart.Form, error) {
	return r.ReadFormWithLimits(limits)
}
