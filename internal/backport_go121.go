//go:build go1.21

package internal

import (
	"context"
)

var AfterFunc = context.AfterFunc
var WithoutCancel = context.WithoutCancel
