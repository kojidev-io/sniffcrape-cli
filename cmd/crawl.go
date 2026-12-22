package cmd

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"

	"github.com/PradnyaKuswara/sniffcrape-cli/internal/services"
	"github.com/PradnyaKuswara/sniffcrape/pkg/logger"
	"github.com/spf13/cobra"
)

// Links to these files are not pages, so the crawler does not download them.
var skippedExtensions = map[string]bool{
	".7z": true, ".apk": true, ".avi": true, ".css": true, ".csv": true, ".dmg": true,
	".doc": true, ".docx": true, ".exe": true, ".gif": true, ".gz": true, ".ico": true,
	".jpeg": true, ".jpg": true, ".js": true, ".json": true, ".mov": true, ".mp3": true,
	".mp4": true, ".msi": true, ".pdf": true, ".png": true, ".ppt": true, ".pptx": true,
	".rar": true, ".svg": true, ".tar": true, ".webm": true, ".webp": true, ".xls": true,
	".xlsx": true, ".xml": true, ".zip": true,
}

func newCrawlCmd() *cobra.Command {
	var opts scrapeOptions
	var maxPages int

	cmd := &cobra.Command{
		Use:   "crawl <url>",
		Short: "Follow the internal links of a website and audit every page",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCrawl(cmd, opts, args[0], maxPages)
		},
	}
	addCommonFlags(cmd, &opts)
	cmd.Flags().IntVar(&maxPages, "max-pages", 50, "stop after requesting this many URLs")
	return cmd
}

func runCrawl(cmd *cobra.Command, opts scrapeOptions, start string, maxPages int) error {
	format, err := opts.validate()
	if err != nil {
		return err
	}
	if maxPages <= 0 {
		return errors.New("--max-pages must be greater than zero")
	}
	start = strings.TrimSpace(start)
	if !strings.Contains(start, "://") {
		start = "https://" + start
	}
	start, ok := pageLink(start)
	if !ok {
		return errors.New("crawl needs a web page address")
	}
	// From here on failures are runtime errors, not usage mistakes.
	cmd.SilenceUsage = true

	initLogger()
	logger.Log.Infof("Crawling %s (at most %d URLs)...", start, maxPages)

	results, requested, broken := crawl(opts.service(), start, maxPages, opts.concurrency)
	if len(results) > 0 {
		if err := writeResults(cmd, opts.output, format, results, true); err != nil {
			return err
		}
	}

	issues := 0
	for _, result := range results {
		issues += len(result.Issues)
	}
	logger.Log.Infof("Audited %d page(s), found %d issue(s)", len(results), issues)
	if broken > 0 {
		return fmt.Errorf("%d of %d URL(s) failed", broken, requested)
	}
	return nil
}

// crawl visits the site breadth first, starting at start. It returns the audited
// pages, the number of URLs requested and the number of those that failed.
func crawl(service *services.ScrapperService, start string, maxPages, concurrency int) (pages []*services.ScrapeResultResponse, requested, broken int) {
	foundOn := map[string]string{start: ""} // every queued URL and the page linking to it
	audited := map[string]bool{}            // final URLs, as several links may redirect to one page
	queue := []string{start}
	site := ""

	for len(queue) > 0 && requested < maxPages {
		batch := queue[:min(len(queue), concurrency, maxPages-requested)]
		queue = queue[len(batch):]
		requested += len(batch)

		ok := map[string]bool{}
		for _, result := range scrapeAll(service, batch, concurrency) {
			ok[result.Url] = true
			final, isPage := pageLink(result.FinalUrl)
			if site == "" { // the start page decides which site is crawled
				site = siteOf(result.FinalUrl)
			}
			// Skip files and pages that redirect to another site.
			if !isPage || siteOf(final) != site || audited[final] || result.StatusCode != 200 || !isHTML(result) {
				continue
			}
			audited[final] = true
			pages = append(pages, result)

			for _, link := range result.InternalLinks {
				next, isPage := pageLink(link)
				if _, seen := foundOn[next]; isPage && !seen {
					foundOn[next] = result.Url
					queue = append(queue, next)
				}
			}
		}
		for _, link := range batch {
			if !ok[link] {
				broken++
				if from := foundOn[link]; from != "" {
					logger.Log.Warnf("Broken link %s (found on %s)", link, from)
				}
			}
		}
	}
	return pages, requested, broken
}

// pageLink normalizes a link to a web page. It reports false for anything else.
func pageLink(link string) (string, bool) {
	u, err := url.Parse(link)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", false
	}
	if skippedExtensions[strings.ToLower(path.Ext(u.Path))] {
		return "", false
	}
	u.Fragment, u.RawFragment = "", ""
	if u.Path == "" {
		u.Path = "/"
	}
	return u.String(), true
}

func siteOf(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Host), "www.")
}

func isHTML(result *services.ScrapeResultResponse) bool {
	return len(result.Issues) != 1 || result.Issues[0] != services.IssueNotHTML
}

func init() {
	rootCmd.AddCommand(newCrawlCmd())
}
