// Package godebug reads explicit GODEBUG overrides for this HTTP implementation.
// The Go 1.28 HTTP call sites use the empty string for their current defaults.
// Do not inherit compatibility defaults selected by the main module's go line.
package godebug

import (
	"os"
	"strings"
)

type Setting string

func New(name string) Setting { return Setting(strings.TrimPrefix(name, "#")) }

// Value returns the last matching entry, as in the Go runtime.
func (s Setting) Value() string {
	var value string
	for fields := os.Getenv("GODEBUG"); fields != ""; {
		var field string
		field, fields, _ = strings.Cut(fields, ",")
		if k, v, ok := strings.Cut(field, "="); ok && k == string(s) {
			value = v
		}
	}
	return value
}
