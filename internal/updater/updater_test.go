package updater

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIsNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"1.0.10", "1.0.9", true},
		{"1.0.9", "1.0.10", false},
		{"1.1.0", "1.0.99", true},
		{"2.0.0", "1.9.9", true},
		{"1.2.3", "1.2.3", false},
		{"1.2.3-beta", "1.2.2", true},
	}
	for _, c := range cases {
		if got := isNewer(c.a, c.b); got != c.want {
			t.Errorf("isNewer(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestParseVersion(t *testing.T) {
	cases := []struct {
		in   string
		want [3]int
	}{
		{"1.2.3", [3]int{1, 2, 3}},
		{" v2.5.0 ", [3]int{2, 5, 0}},
		{"1.2", [3]int{1, 2, 0}},
		{"1.2.3-beta+meta", [3]int{1, 2, 3}},
		{"not-a-version", [3]int{0, 0, 0}},
	}
	for _, c := range cases {
		if got := parseVersion(c.in); got != c.want {
			t.Errorf("parseVersion(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestLatestFromURLSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Accept") != "application/vnd.github+json" {
			t.Errorf("Accept = %q", r.Header.Get("Accept"))
		}
		if !strings.HasPrefix(r.Header.Get("User-Agent"), "SMBLens-UpdateChecker/") {
			t.Errorf("User-Agent = %q", r.Header.Get("User-Agent"))
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"tag_name":"v2.0.0","html_url":"https://example.test/release"}`)
	}))
	defer srv.Close()

	res, err := latestFromURL("1.1.9", srv.URL)
	if err != nil {
		t.Fatalf("latestFromURL: %v", err)
	}
	if !res.Available || res.Current != "1.1.9" || res.Latest != "2.0.0" || res.URL != "https://example.test/release" {
		t.Fatalf("result = %+v", res)
	}
}

func TestLatestFromURLPrereleaseIsNotOffered(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"tag_name":"v9.0.0-rc.1","html_url":"https://example.test/pre"}`)
	}))
	defer srv.Close()

	res, err := latestFromURL("1.1.16", srv.URL)
	if err != nil {
		t.Fatalf("latestFromURL: %v", err)
	}
	if res.Available {
		t.Fatalf("prerelease must not be offered: %+v", res)
	}
}

func TestLatestFromURLErrors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{"http_error", http.StatusForbidden, `{"message":"rate limit"}`},
		{"empty_info", http.StatusOK, `{"tag_name":"","html_url":""}`},
		{"bad_json", http.StatusOK, `{`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(c.status)
				fmt.Fprint(w, c.body)
			}))
			defer srv.Close()
			if _, err := latestFromURL("1.1.9", srv.URL); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
