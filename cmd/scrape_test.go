package cmd

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/PradnyaKuswara/sniffcrape-cli/internal/services"
)

// setup moves into a scratch directory and serves pages whose title is the path.
func setup(t *testing.T) string {
	t.Helper()
	// The logger writes into the working directory and never closes its file,
	// so removal is best effort: t.TempDir would fail the test on Windows.
	dir, err := os.MkdirTemp("", "sniffcrape-test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	t.Chdir(dir)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<title>" + r.URL.Path + "</title>"))
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func run(args ...string) (string, error) {
	var out bytes.Buffer
	cmd := newScrapeCmd()
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func titles(t *testing.T, data string) []string {
	t.Helper()
	var results []services.ScrapeResultResponse
	if err := json.Unmarshal([]byte(data), &results); err != nil {
		t.Fatalf("not a JSON list: %v: %q", err, data)
	}
	var got []string
	for _, r := range results {
		got = append(got, r.Title)
	}
	return got
}

func TestScrapeSingleURL(t *testing.T) {
	base := setup(t)

	out, err := run("-u", base+"/a", "--format", "json")
	if err != nil {
		t.Fatal(err)
	}
	var result services.ScrapeResultResponse
	if err := json.Unmarshal([]byte(out), &result); err != nil || result.Title != "/a" {
		t.Fatalf("want one JSON object, got %v: %q", err, out)
	}
}

func TestScrapeManyURLs(t *testing.T) {
	base := setup(t)
	list := "\ufeff# comment\r\n" + base + "/b\r\n\r\n" + base + "/missing\r\n" + base + "/c\r\n" + base + "/a\r\n"
	if err := os.WriteFile("urls.txt", []byte(list), 0o600); err != nil {
		t.Fatal(err)
	}

	out, err := run("-u", base+"/a", "-f", "urls.txt", "--concurrency", "2", "--format", "json")
	if err == nil || !strings.Contains(err.Error(), "1 of 4") {
		t.Fatalf("error = %v, want 1 of 4 failed", err)
	}
	if got := strings.Join(titles(t, out), ","); got != "/a,/b,/c" {
		t.Fatalf("titles = %s, want /a,/b,/c", got)
	}
}

func TestScrapeToFile(t *testing.T) {
	base := setup(t)

	out, err := run("-u", base+"/a", "-u", base+"/b", "-o", "out.csv")
	if err != nil || out != "" {
		t.Fatalf("err = %v, stdout = %q", err, out)
	}
	file, err := os.Open("out.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0][0] != "title" || rows[1][0] != "/a" || rows[2][0] != "/b" {
		t.Fatalf("unexpected rows: %q", rows)
	}

	// A run without any result must not overwrite the previous file.
	before, _ := os.ReadFile("out.csv")
	if _, err := run("-u", base+"/missing", "-o", "out.csv"); err == nil {
		t.Fatal("expected an error")
	}
	if after, _ := os.ReadFile("out.csv"); !bytes.Equal(before, after) {
		t.Fatal("output file was overwritten by a failed run")
	}
}

func TestScrapeInvalidFlags(t *testing.T) {
	base := setup(t)
	for _, args := range [][]string{
		{},
		{"-u", " "},
		{"-u", base, "--format", "xml"},
		{"-u", base, "--concurrency", "0"},
		{"-u", base, "--timeout", "0s"},
		{"-f", "no-such-file"},
	} {
		if _, err := run(args...); err == nil {
			t.Errorf("%q: expected an error", args)
		}
	}
}

func TestSafeCell(t *testing.T) {
	for in, want := range map[string]string{"=1+1": "'=1+1", "@x": "'@x", "plain": "plain", "": ""} {
		if got := safeCell(in); got != want {
			t.Errorf("safeCell(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestScrapeTextByDefault(t *testing.T) {
	base := setup(t)

	out, err := run("-u", base+"/a", "-u", base+"/b")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{base + "/a   200", "Title         : /a\n", "Description   : -\n", "IMAGES (0)\n  -\n", "  h1 is missing\n", base + "/b   200"} {
		if !strings.Contains(out, want) {
			t.Errorf("output misses %q:\n%s", want, out)
		}
	}
	if got := printable("a\x1b[31mb\u009bc"); got != "a[31mbc" {
		t.Errorf("printable = %q", got)
	}
}
