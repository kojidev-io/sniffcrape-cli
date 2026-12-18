package services

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

func TestScrapeColly(t *testing.T) {
	var gotAgent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAgent = r.UserAgent()
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<html><head><title> My  Page </title>
<link rel="canonical" href="/canon"><meta property="og:image" content="/og.png"></head>
<body><h1>
  Hello   <b>World</b> </h1><h2>  </h2><img><img src="/a.png"><img src="/a.png">
<a href="/x">1</a><a href="/x">2</a><a href="#top">3</a><a href="">4</a>
<svg><title>icon</title></svg><img src="/b.png" alt="">
<a href="https://other.example/y">5</a><a href="mailto:a@b.co">6</a>
<script type="application/ld+json">{"@type":"Product"}</script>
<script type="application/ld+json">{broken</script></body></html>`))
	}))
	defer server.Close()

	s := NewScrapperService()
	s.UserAgent = "test-agent"
	got, err := s.ScrapeColly(server.URL)
	if err != nil {
		t.Fatal(err)
	}

	checks := map[string][2]any{
		"user agent": {gotAgent, "test-agent"},
		"title":      {got.Title, "My Page"},
		"canonical":  {got.Canonical, server.URL + "/canon"},
		"og image":   {got.OgImage, server.URL + "/og.png"},
		"og url":     {got.OgUrl, ""},
		"h1":         {got.H1, []string{"Hello World"}},
		"h2":         {got.H2, []string{}},
		"images":     {got.Images, []string{server.URL + "/a.png", server.URL + "/b.png"}},
		"links":      {got.Links, []string{server.URL + "/x", "https://other.example/y", "mailto:a@b.co"}},
		"internal":   {got.InternalLinks, []string{server.URL + "/x"}},
		"external":   {got.ExternalLinks, []string{"https://other.example/y"}},
		"no alt":     {got.ImagesMissingAlt, []string{server.URL + "/a.png"}},
		"status":     {got.StatusCode, 200},
		"final url":  {got.FinalUrl, server.URL},
		"json-ld":    {got.JSONLD, []json.RawMessage{json.RawMessage(`{"@type":"Product"}`)}},
		"issues": {got.Issues, []string{
			"meta description is missing",
			"html lang attribute is missing",
			"viewport meta is missing",
			"1 image(s) without an alt attribute",
			"1 invalid JSON-LD block(s)",
		}},
		"scripts": {got.Scripts, []string{}},
	}
	for name, c := range checks {
		if !reflect.DeepEqual(c[0], c[1]) {
			t.Errorf("%s = %#v, want %#v", name, c[0], c[1])
		}
	}
}

func TestScrapeCollyErrors(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			<-release
			return
		}
		http.NotFound(w, r)
	}))
	defer server.Close()
	defer close(release)

	s := NewScrapperService()
	s.Timeout = 100 * time.Millisecond
	for _, path := range []string{"/missing", "/slow"} {
		if _, err := s.ScrapeColly(server.URL + path); err == nil {
			t.Errorf("%s: expected an error", path)
		}
	}
}
