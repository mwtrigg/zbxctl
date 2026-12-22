package config

import (
	"net/url"
	"strings"
)

// sameAddress compares two urls, ignoring what does not change where a request
// goes: the case of the scheme and host, an explicit default port and a trailing
// slash. Anything it cannot parse is compared as text.
func sameAddress(a, b string) bool { return canonical(a) == canonical(b) }

func canonical(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return strings.TrimRight(raw, "/")
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	switch u.Scheme {
	case "https":
		u.Host = strings.TrimSuffix(u.Host, ":443")
	case "http":
		u.Host = strings.TrimSuffix(u.Host, ":80")
	}
	u.Path, u.RawPath = strings.TrimRight(u.Path, "/"), strings.TrimRight(u.RawPath, "/")
	return u.String()
}
