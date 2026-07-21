// Package tmplfunc provides a set of useful functions for templates.
package tmplfunc

import "strings"

var FuncMap = map[string]any{
	// Strings.
	"center":  center,
	"ljust":   ljust,
	"lower":   strings.ToLower,
	"replace": replace,
	"rjust":   rjust,
	"trim":    strings.TrimSpace,
	"upper":   strings.ToUpper,
}
