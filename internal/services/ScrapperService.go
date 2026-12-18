package services

import (
	"encoding/json"
	"net/url"
	"strings"
	"time"

	"github.com/gocolly/colly"
)

const (
	DefaultTimeout   = 15 * time.Second
	DefaultUserAgent = "sniffcrape-cli/1.0 (+https://github.com/PradnyaKuswara/sniffcrape-cli)"
)

type ScrapperService struct {
	Timeout   time.Duration
	UserAgent string
}

type ScrapeResultResponse struct {
	Title       string `json:"title"`
	Url         string `json:"url"`
	Description string `json:"description"`
	Keywords    string `json:"keywords"`
	Canonical   string `json:"canonical"`
	Robots      string `json:"robots"`
	Viewport    string `json:"viewport"`
	Charset     string `json:"charset"`
	Author      string `json:"author"`

	OgTitle string `json:"og_title"`
	OgDesc  string `json:"og_description"`
	OgImage string `json:"og_image"`
	OgUrl   string `json:"og_url"`

	TwTitle string `json:"twitter_title"`
	TwDesc  string `json:"twitter_description"`
	TwImage string `json:"twitter_image"`
	TwCard  string `json:"twitter_card"`

	H1 []string `json:"h1"`
	H2 []string `json:"h2"`
	H3 []string `json:"h3"`

	Images   []string `json:"images"`
	Links    []string `json:"links"`
	Favicons []string `json:"favicons"`
	Scripts  []string `json:"scripts"`

	FinalUrl       string `json:"final_url"` // after redirects
	StatusCode     int    `json:"status_code"`
	ResponseTimeMs int64  `json:"response_time_ms"`
	Lang           string `json:"lang"`

	InternalLinks    []string          `json:"internal_links"`
	ExternalLinks    []string          `json:"external_links"`
	ImagesMissingAlt []string          `json:"images_missing_alt"`
	JSONLD           []json.RawMessage `json:"json_ld"`
	Issues           []string          `json:"issues"`
}

func NewScrapperService() *ScrapperService {
	return &ScrapperService{Timeout: DefaultTimeout, UserAgent: DefaultUserAgent}
}

// absoluteURL resolves ref against the page URL. An empty ref stays empty
// instead of resolving to the page itself.
func absoluteURL(e *colly.HTMLElement, ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	return e.Request.AbsoluteURL(ref)
}

// cleanText trims text and collapses inner whitespace.
func cleanText(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// nonEmpty drops empty values. The result is never nil, so it encodes as [].
func nonEmpty(values []string) []string {
	result := make([]string, 0, len(values))
	for _, v := range values {
		if v != "" {
			result = append(result, v)
		}
	}
	return result
}

// unique drops empty and repeated values, keeping the first-seen order.
func unique(values []string) []string {
	seen := make(map[string]bool, len(values))
	result := make([]string, 0, len(values))
	for _, v := range nonEmpty(values) {
		if !seen[v] {
			seen[v] = true
			result = append(result, v)
		}
	}
	return result
}

func (s *ScrapperService) ScrapeColly(pageURL string) (*ScrapeResultResponse, error) {
	c := colly.NewCollector()
	c.UserAgent = s.UserAgent
	c.SetRequestTimeout(s.Timeout)

	var (
		title, description, keywords, canonical string
		ogTitle, ogDesc, ogImage, ogUrl         string
		twTitle, twDesc, twImage, twCard        string
		robots, viewport, charset, author       string

		h1s, h2s, h3s []string
		imageUrls     []string
		links         []string
		favicons      []string
		scripts       []string

		lang          string
		missingAlt    []string
		jsonLD        = []json.RawMessage{}
		invalidJSONLD int

		finalURL    *url.URL
		statusCode  int
		contentType string
	)

	c.OnResponse(func(r *colly.Response) {
		finalURL = r.Request.URL
		statusCode = r.StatusCode
		contentType = r.Headers.Get("Content-Type")
	})

	c.OnHTML("html", func(e *colly.HTMLElement) {
		lang = strings.TrimSpace(e.Attr("lang"))
	})

	// Structured data
	c.OnHTML(`script[type="application/ld+json"]`, func(e *colly.HTMLElement) {
		block := []byte(strings.TrimSpace(e.Text))
		if json.Valid(block) {
			jsonLD = append(jsonLD, block)
		} else {
			invalidJSONLD++
		}
	})

	// Title
	c.OnHTML("title", func(e *colly.HTMLElement) {
		if title == "" { // ignore later <title> tags, e.g. inside SVG
			title = cleanText(e.Text)
		}
	})

	// Meta Tags
	c.OnHTML(`meta[name="description"]`, func(e *colly.HTMLElement) {
		description = e.Attr("content")
	})
	c.OnHTML(`meta[name="keywords"]`, func(e *colly.HTMLElement) {
		keywords = e.Attr("content")
	})
	c.OnHTML(`meta[name="robots"]`, func(e *colly.HTMLElement) {
		robots = e.Attr("content")
	})
	c.OnHTML(`meta[name="viewport"]`, func(e *colly.HTMLElement) {
		viewport = e.Attr("content")
	})
	c.OnHTML(`meta[charset]`, func(e *colly.HTMLElement) {
		charset = e.Attr("charset")
	})
	c.OnHTML(`meta[name="author"]`, func(e *colly.HTMLElement) {
		author = e.Attr("content")
	})

	// Canonical
	c.OnHTML(`link[rel="canonical"]`, func(e *colly.HTMLElement) {
		canonical = absoluteURL(e, e.Attr("href"))
	})

	// Open Graph Tags
	c.OnHTML(`meta[property="og:title"]`, func(e *colly.HTMLElement) {
		ogTitle = e.Attr("content")
	})
	c.OnHTML(`meta[property="og:description"]`, func(e *colly.HTMLElement) {
		ogDesc = e.Attr("content")
	})
	c.OnHTML(`meta[property="og:image"]`, func(e *colly.HTMLElement) {
		ogImage = absoluteURL(e, e.Attr("content"))
	})
	c.OnHTML(`meta[property="og:url"]`, func(e *colly.HTMLElement) {
		ogUrl = absoluteURL(e, e.Attr("content"))
	})

	// Twitter Card Tags
	c.OnHTML(`meta[name="twitter:title"]`, func(e *colly.HTMLElement) {
		twTitle = e.Attr("content")
	})
	c.OnHTML(`meta[name="twitter:description"]`, func(e *colly.HTMLElement) {
		twDesc = e.Attr("content")
	})
	c.OnHTML(`meta[name="twitter:image"]`, func(e *colly.HTMLElement) {
		twImage = absoluteURL(e, e.Attr("content"))
	})
	c.OnHTML(`meta[name="twitter:card"]`, func(e *colly.HTMLElement) {
		twCard = e.Attr("content")
	})

	// Headings
	c.OnHTML("h1", func(e *colly.HTMLElement) {
		h1s = append(h1s, cleanText(e.Text))
	})
	c.OnHTML("h2", func(e *colly.HTMLElement) {
		h2s = append(h2s, cleanText(e.Text))
	})
	c.OnHTML("h3", func(e *colly.HTMLElement) {
		h3s = append(h3s, cleanText(e.Text))
	})

	// Images
	c.OnHTML("img", func(e *colly.HTMLElement) {
		src := absoluteURL(e, e.Attr("src"))
		if src != "" {
			imageUrls = append(imageUrls, src)
			// alt="" is valid: it marks a decorative image.
			if _, ok := e.DOM.Attr("alt"); !ok {
				missingAlt = append(missingAlt, src)
			}
		}
	})

	// Links
	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		href := absoluteURL(e, e.Attr("href"))
		if href != "" {
			links = append(links, href)
		}
	})

	// Favicons
	c.OnHTML(`link[rel="icon"], link[rel="shortcut icon"], link[rel="apple-touch-icon"]`, func(e *colly.HTMLElement) {
		icon := absoluteURL(e, e.Attr("href"))
		if icon != "" {
			favicons = append(favicons, icon)
		}
	})

	// External scripts
	c.OnHTML("script[src]", func(e *colly.HTMLElement) {
		src := absoluteURL(e, e.Attr("src"))
		if src != "" {
			scripts = append(scripts, src)
		}
	})

	// Start scraping
	start := time.Now()
	if err := c.Visit(pageURL); err != nil {
		return nil, err
	}
	elapsed := time.Since(start)

	internalLinks, externalLinks := splitLinks(finalURL, unique(links))

	result := &ScrapeResultResponse{
		Title:       title,
		Url:         pageURL,
		Description: description,
		Keywords:    keywords,
		Canonical:   canonical,
		Robots:      robots,
		Viewport:    viewport,
		Charset:     charset,
		Author:      author,

		OgTitle: ogTitle,
		OgDesc:  ogDesc,
		OgImage: ogImage,
		OgUrl:   ogUrl,

		TwTitle: twTitle,
		TwDesc:  twDesc,
		TwImage: twImage,
		TwCard:  twCard,

		H1:     nonEmpty(h1s),
		H2:     nonEmpty(h2s),
		H3:     nonEmpty(h3s),
		Images: unique(imageUrls),
		Links:  unique(links),

		Favicons: unique(favicons),
		Scripts:  unique(scripts),

		FinalUrl:       finalURL.String(),
		StatusCode:     statusCode,
		ResponseTimeMs: elapsed.Milliseconds(),
		Lang:           lang,

		InternalLinks:    internalLinks,
		ExternalLinks:    externalLinks,
		ImagesMissingAlt: unique(missingAlt),
		JSONLD:           jsonLD,
	}

	// Colly only parses HTML, so SEO checks on other content would be noise.
	if strings.Contains(strings.ToLower(contentType), "html") {
		result.Issues = findIssues(result, invalidJSONLD)
	} else {
		result.Issues = []string{"not an HTML page"}
	}
	return result, nil
}
