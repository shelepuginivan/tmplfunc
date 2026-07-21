// Package tmplfunc provides a set of useful functions for templates.
package tmplfunc

import "strings"

var FuncMap = map[string]any{
	// Strings.
	"trim":       strings.TrimSpace,
	"center":     center,
	"ljust":      ljust,
	"rjust":      rjust,
	"lower":      strings.ToLower,
	"upper":      strings.ToUpper,
	"replace":    replace,
	"contains":   pipeline(strings.Contains),
	"endswith":   pipeline(strings.HasSuffix),
	"startswith": pipeline(strings.HasPrefix),
	"trimprefix": pipeline(strings.TrimPrefix),
	"trimsuffix": pipeline(strings.TrimSuffix),
	"index":      pipeline(strings.Index),
	"rindex":     pipeline(strings.LastIndex),
}
