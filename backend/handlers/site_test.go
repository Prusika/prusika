package handlers

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParsePublicURL(t *testing.T) {
	for value, want := range map[string]string{
		"":                            "",
		"https://racklog.example":     "https://racklog.example",
		" https://racklog.example/ ":  "https://racklog.example",
		"http://racklog.example:8080": "http://racklog.example:8080",
	} {
		if got, err := parsePublicURL(value); err != nil || got != want {
			t.Errorf("parsePublicURL(%q) = %q, %v, want %q", value, got, err, want)
		}
	}
	for _, value := range []string{
		"racklog.example", "ftp://racklog.example", "https://", "https://:443",
		"https://racklog.example/app", "https://racklog.example/?a=b", "https://user@racklog.example",
	} {
		if got, err := parsePublicURL(value); err == nil {
			t.Errorf("parsePublicURL(%q) = %q, want an error", value, got)
		}
	}
}

func TestForSearchEngines(t *testing.T) {
	before := publicURL
	t.Cleanup(func() { publicURL = before })

	webApp := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	})
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		ForSearchEngines(webApp).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}

	publicURL = ""
	for _, path := range []string{"/", "/robots.txt", "/sitemap.xml"} {
		if rec := get(path); rec.Code != http.StatusTeapot || rec.Header().Get("Link") != "" {
			t.Errorf("without PUBLIC_URL, %s is not left to the web app", path)
		}
	}

	publicURL = "https://racklog.example"
	if rec := get("/robots.txt"); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), "Sitemap: https://racklog.example/sitemap.xml\n") {
		t.Errorf("robots.txt: %d %q", rec.Code, rec.Body)
	}

	var sitemap struct {
		Locations []string `xml:"url>loc"`
	}
	if err := xml.Unmarshal(get("/sitemap.xml").Body.Bytes(), &sitemap); err != nil {
		t.Fatalf("sitemap.xml: %v", err)
	}
	if len(sitemap.Locations) != 1 || sitemap.Locations[0] != "https://racklog.example/" {
		t.Errorf("sitemap.xml lists %q", sitemap.Locations)
	}

	if rec := get("/"); rec.Code != http.StatusTeapot ||
		rec.Header().Get("Link") != `<https://racklog.example/>; rel="canonical"` {
		t.Errorf("start page: %d, Link %q", rec.Code, rec.Header().Get("Link"))
	}
	if rec := get("/favicon.svg"); rec.Code != http.StatusTeapot || rec.Header().Get("Link") != "" {
		t.Errorf("other files: %d, Link %q", rec.Code, rec.Header().Get("Link"))
	}
}
