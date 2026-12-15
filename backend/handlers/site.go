package handlers

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// parsePublicURL checks PUBLIC_URL, the address visitors reach RackLog at, and
// returns it without a slash at the end. Empty stays empty.
func parsePublicURL(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" ||
		u.User != nil || strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("PUBLIC_URL must look like https://racklog.example.com, got %q", value)
	}
	return u.Scheme + "://" + u.Host, nil
}

// ForSearchEngines adds what search engines look for to the web app: a
// robots.txt, a sitemap with the start page (all other pages live behind the
// URL hash) and the canonical address, so a second domain that serves the
// same RackLog does not count as a copy. The addresses in them have to be
// complete, so without PUBLIC_URL the web app is served as it is.
func ForSearchEngines(webApp http.Handler) http.Handler {
	if publicURL == "" {
		return webApp
	}
	robots := "User-agent: *\nAllow: /\n\nSitemap: " + publicURL + "/sitemap.xml\n"
	sitemap := `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url>
    <loc>` + publicURL + `/</loc>
  </url>
</urlset>
`
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/robots.txt":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			fmt.Fprint(w, robots)
		case "/sitemap.xml":
			w.Header().Set("Content-Type", "application/xml; charset=utf-8")
			fmt.Fprint(w, sitemap)
		case "/":
			w.Header().Set("Link", "<"+publicURL+`/>; rel="canonical"`)
			webApp.ServeHTTP(w, r)
		default:
			webApp.ServeHTTP(w, r)
		}
	})
}
