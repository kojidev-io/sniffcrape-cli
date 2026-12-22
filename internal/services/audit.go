package services

import (
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
)

// IssueNotHTML is the only issue reported for content that is not an HTML page.
const IssueNotHTML = "not an HTML page"

// Common limits before search engines truncate the text in their results.
const (
	maxTitleLength       = 60
	maxDescriptionLength = 160
)

// splitLinks separates web links by whether they stay on the site of pageURL.
// A leading "www." is ignored. Other schemes such as mailto: are in neither list.
func splitLinks(pageURL *url.URL, links []string) (internal, external []string) {
	siteOf := func(u *url.URL) string {
		return strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	}
	internal, external = []string{}, []string{}
	for _, link := range links {
		u, err := url.Parse(link)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
			continue
		}
		if siteOf(u) == siteOf(pageURL) {
			internal = append(internal, link)
		} else {
			external = append(external, link)
		}
	}
	return internal, external
}

// findIssues lists the common SEO problems of a scraped HTML page.
func findIssues(r *ScrapeResultResponse, invalidJSONLD int) []string {
	issues := []string{}
	add := func(format string, args ...any) {
		issues = append(issues, fmt.Sprintf(format, args...))
	}
	checkText := func(name, value string, limit int) {
		if length := utf8.RuneCountInString(value); length == 0 {
			add("%s is missing", name)
		} else if length > limit {
			add("%s is too long (%d characters, recommended at most %d)", name, length, limit)
		}
	}

	checkText("title", r.Title, maxTitleLength)
	checkText("meta description", r.Description, maxDescriptionLength)

	switch len(r.H1) {
	case 0:
		add("h1 is missing")
	case 1:
	default:
		add("page has %d h1 headings, recommended 1", len(r.H1))
	}

	for _, field := range []struct{ name, value string }{
		{"canonical link", r.Canonical},
		{"html lang attribute", r.Lang},
		{"viewport meta", r.Viewport},
		{"og:image", r.OgImage},
	} {
		if field.value == "" {
			add("%s is missing", field.name)
		}
	}

	if n := len(r.ImagesMissingAlt); n > 0 {
		add("%d image(s) without an alt attribute", n)
	}
	if strings.Contains(strings.ToLower(r.Robots), "noindex") {
		add("robots meta blocks indexing (noindex)")
	}
	if invalidJSONLD > 0 {
		add("%d invalid JSON-LD block(s)", invalidJSONLD)
	}
	return issues
}
