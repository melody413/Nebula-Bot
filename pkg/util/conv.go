package util

import (
	stdhttp "net/http"

	"nebula/third_party/http"

	"github.com/Nebulabots/go-astilectron"
)

func ConvertAstilectronCookies(cookies []astilectron.SessionCookie) (httpCookies []*stdhttp.Cookie) {
	httpCookies = make([]*stdhttp.Cookie, 0)
	for _, c := range cookies {
		expires := ""
		if c.ExpirationDate != nil {
			expires = string(int(*c.ExpirationDate))
		}

		n := stdhttp.Cookie{
			Name:       c.Name,
			Value:      c.Value,
			Path:       c.Path,
			Domain:     c.Domain,
			RawExpires: expires,
			Secure:     *c.Secure,
			HttpOnly:   *c.HttpOnly,
		}

		httpCookies = append(httpCookies, &n)
	}

	return
}

// ConvertToThirdPartyCookies converts []*net/http.Cookie to []*nebula/third_party/http.Cookie
func ConvertToThirdPartyCookies(cookies []*stdhttp.Cookie) []*http.Cookie {
	thirdPartyCookies := make([]*http.Cookie, 0, len(cookies))
	for _, c := range cookies {
		thirdPartyCookie := &http.Cookie{
			Name:       c.Name,
			Value:      c.Value,
			Path:       c.Path,
			Domain:     c.Domain,
			RawExpires: c.RawExpires,
			Secure:     c.Secure,
			HttpOnly:   c.HttpOnly,
		}

		// Convert expires if present
		if !c.Expires.IsZero() {
			thirdPartyCookie.Expires = c.Expires
		}

		// Convert MaxAge if present
		if c.MaxAge != 0 {
			thirdPartyCookie.MaxAge = c.MaxAge
		}

		thirdPartyCookies = append(thirdPartyCookies, thirdPartyCookie)
	}

	return thirdPartyCookies
}
