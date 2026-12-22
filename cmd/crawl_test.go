package cmd

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestCrawl(t *testing.T) {
	setup(t) // scratch directory for the log file

	external := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("external site was requested: %s", r.URL)
	}))
	defer external.Close()

	var mu sync.Mutex
	hits := map[string]int{}
	pages := map[string]string{
		"/":  `<title>home</title><a href="/a">a</a><a href="/a#part">a again</a><a href="/gone">x</a><a href="/file.pdf">pdf</a><a href="/away">away</a><a href="` + external.URL + `">ext</a>`,
		"/a": `<title>a</title><a href="/">home</a><a href="/b">b</a><a href="/old">old</a>`,
		"/b": `<title>b</title>`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits[r.URL.Path]++
		mu.Unlock()
		switch body, ok := pages[r.URL.Path]; {
		case r.URL.Path == "/old":
			http.Redirect(w, r, "/b", http.StatusMovedPermanently)
		case r.URL.Path == "/away":
			// An internal link that turns out not to be a page is left out.
			w.Header().Set("Content-Type", "text/plain")
			_, _ = io.WriteString(w, "not a page")
		case ok:
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, body)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	runCrawlCmd := func(args ...string) (string, error) {
		var out strings.Builder
		cmd := newCrawlCmd()
		cmd.SetOut(&out)
		cmd.SetErr(io.Discard)
		cmd.SetArgs(args)
		err := cmd.Execute()
		return out.String(), err
	}

	out, err := runCrawlCmd(server.URL, "--concurrency", "2", "--format", "json")
	if err == nil || !strings.Contains(err.Error(), "1 of 6") {
		t.Fatalf("error = %v, want 1 of 6 failed", err)
	}
	if got := strings.Join(titles(t, out), ","); got != "home,a,b" {
		t.Fatalf("titles = %s, want home,a,b", got)
	}
	if hits["/file.pdf"] != 0 || hits["/"] != 1 || hits["/a"] != 1 {
		t.Fatalf("unexpected requests: %v", hits)
	}

	out, err = runCrawlCmd(server.URL, "--max-pages", "2", "--format", "json")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(titles(t, out), ","); got != "home,a" {
		t.Fatalf("titles = %s, want home,a", got)
	}

	for _, args := range [][]string{{}, {"ftp://x"}, {server.URL, "--max-pages", "0"}} {
		if _, err := runCrawlCmd(args...); err == nil {
			t.Errorf("%q: expected an error", args)
		}
	}
}
