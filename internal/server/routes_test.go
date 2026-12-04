package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestWebUIAssets(t *testing.T) {
	app := newApp(3, "\t", nil)
	for _, tc := range []struct{ path, contentType, body string }{
		{"/", "text/html", PAGE_DOCUMENT},
		{"/base.css", "text/css", string(CACHE_STYLESHEET)},
		{"/base.js", "text/javascript", PAGE_SCRIPT},
	} {
		t.Run(tc.path, func(t *testing.T) {
			res, err := app.Test(httptest.NewRequest(http.MethodGet, tc.path, nil))
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			body, err := io.ReadAll(res.Body)
			if err != nil || res.StatusCode != http.StatusOK || string(body) != tc.body {
				t.Fatalf("GET %s returned status %d, %d bytes, error %v", tc.path, res.StatusCode, len(body), err)
			}
			contentType := res.Header.Get("Content-Type")
			if !strings.HasPrefix(contentType, tc.contentType) && !(tc.path == "/base.js" && strings.HasPrefix(contentType, "application/javascript")) {
				t.Errorf("GET %s Content-Type = %q", tc.path, contentType)
			}
		})
	}
}

func TestWebUIFormatsSubmittedCode(t *testing.T) {
	app := newApp(3, "\t", func(source string, indent int, char string) (string, error) {
		if source != "events {}" || indent != 3 || char != "\t" {
			t.Errorf("unexpected formatter input %q, %d, %q", source, indent, char)
		}
		return "events {\n}", nil
	})
	req := httptest.NewRequest(http.MethodPost, "/format", strings.NewReader(url.Values{"code": {"events {}"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != http.StatusOK || !strings.Contains(string(body), "events {\n}") {
		t.Fatalf("POST /format returned status %d, result missing from %d bytes, error %v", res.StatusCode, len(body), err)
	}
}
