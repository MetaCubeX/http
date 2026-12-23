//go:build go1.21

package internal

import (
	"context"
	"errors"
)

var AfterFunc = context.AfterFunc
var WithoutCancel = context.WithoutCancel

var ErrUnsupported = errors.ErrUnsupported
