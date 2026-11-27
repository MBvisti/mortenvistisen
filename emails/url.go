package emails

import (
	"net/url"
	"strings"
)

// Exported templates use text/template HTML escaping, which does not filter
// dangerous URL schemes. Match html/template's safe URL behavior for attributes.
func safeURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "" && !strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https") && !strings.EqualFold(u.Scheme, "mailto")) {
		return "#ZgotmplZ"
	}
	return raw
}
