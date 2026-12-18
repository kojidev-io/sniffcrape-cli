package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/PradnyaKuswara/sniffcrape-cli/internal/services"
	"github.com/PradnyaKuswara/sniffcrape/pkg/logger"
	"github.com/spf13/cobra"
)

type scrapeOptions struct {
	urls        []string
	urlFile     string
	output      string
	format      string
	concurrency int
	timeout     time.Duration
	userAgent   string
}

func newScrapeCmd() *cobra.Command {
	var opts scrapeOptions

	cmd := &cobra.Command{
		Use:   "scrape",
		Short: "Scrape one or more website URLs",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runScrape(cmd, opts)
		},
	}

	flags := cmd.Flags()
	flags.StringArrayVarP(&opts.urls, "url", "u", nil, "URL to scrape (repeatable)")
	flags.StringVarP(&opts.urlFile, "file", "f", "", "file with one URL per line (# starts a comment)")
	flags.StringVarP(&opts.output, "output", "o", "", "write the result to this file instead of stdout")
	flags.StringVar(&opts.format, "format", "", "json or csv (default: from the --output extension, else json)")
	flags.IntVar(&opts.concurrency, "concurrency", 5, "number of URLs scraped at the same time")
	flags.DurationVar(&opts.timeout, "timeout", services.DefaultTimeout, "request timeout, e.g. 30s")
	flags.StringVar(&opts.userAgent, "user-agent", services.DefaultUserAgent, "User-Agent header")
	cmd.MarkFlagsOneRequired("url", "file")
	return cmd
}

func runScrape(cmd *cobra.Command, opts scrapeOptions) error {
	if opts.timeout <= 0 {
		return errors.New("--timeout must be greater than zero")
	}
	if opts.concurrency <= 0 {
		return errors.New("--concurrency must be greater than zero")
	}
	format, err := resolveFormat(opts.format, opts.output)
	if err != nil {
		return err
	}
	urls, err := collectURLs(opts.urls, opts.urlFile)
	if err != nil {
		return err
	}
	// From here on failures are runtime errors, not usage mistakes.
	cmd.SilenceUsage = true

	initLogger()
	logger.Log.Infof("Starting Sniffcrape for %d URL(s)...", len(urls))

	service := services.NewScrapperService()
	service.Timeout = opts.timeout
	service.UserAgent = opts.userAgent
	results := scrapeAll(service, urls, opts.concurrency)

	failed := len(urls) - len(results)
	// With nothing to report, leave an existing output file untouched.
	if len(results) > 0 {
		// A list is used whenever several URLs could have been requested, so
		// the JSON shape does not depend on how many of them succeeded.
		asList := opts.urlFile != "" || len(urls) > 1
		var data bytes.Buffer
		if err := encodeResults(&data, format, results, asList); err != nil {
			return fmt.Errorf("format result: %w", err)
		}
		if opts.output == "" {
			_, err = cmd.OutOrStdout().Write(data.Bytes())
		} else {
			err = writeFile(opts.output, data.Bytes())
		}
		if err != nil {
			return fmt.Errorf("write result: %w", err)
		}
		if opts.output != "" {
			logger.Log.Infof("Saved %d result(s) to %s", len(results), opts.output)
		}
	}

	if failed > 0 {
		return fmt.Errorf("%d of %d URL(s) failed", failed, len(urls))
	}
	logger.Log.Info("Scraping completed successfully")
	return nil
}

// scrapeAll scrapes the URLs in parallel and returns the successful results in
// input order. Failures are logged.
func scrapeAll(service *services.ScrapperService, urls []string, concurrency int) []*services.ScrapeResultResponse {
	found := make([]*services.ScrapeResultResponse, len(urls))
	slots := make(chan struct{}, concurrency)
	var wg sync.WaitGroup

	for i, url := range urls {
		slots <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-slots }()

			result, err := service.ScrapeColly(url)
			if err != nil {
				logger.Log.Errorf("Error scraping %s: %v", url, err)
				return
			}
			found[i] = result
		}()
	}
	wg.Wait()

	results := make([]*services.ScrapeResultResponse, 0, len(urls))
	for _, result := range found {
		if result != nil {
			results = append(results, result)
		}
	}
	return results
}

// collectURLs merges the --url values with the lines of the --file, dropping
// blanks, comments and repeats.
func collectURLs(flagURLs []string, path string) ([]string, error) {
	all := append([]string(nil), flagURLs...)
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read URL file: %w", err)
		}
		text := strings.TrimPrefix(string(data), "\ufeff") // Windows editors add a BOM
		all = append(all, strings.Split(text, "\n")...)
	}

	seen := make(map[string]bool, len(all))
	var urls []string
	for _, url := range all {
		url = strings.TrimSpace(url)
		if url == "" || strings.HasPrefix(url, "#") || seen[url] {
			continue
		}
		seen[url] = true
		urls = append(urls, url)
	}
	if len(urls) == 0 {
		return nil, errors.New("no URL to scrape")
	}
	return urls, nil
}

// initLogger sends console logs to stderr so that stdout carries only results.
// The logger package always binds to os.Stdout, hence the temporary swap.
func initLogger() {
	stdout := os.Stdout
	os.Stdout = os.Stderr
	defer func() { os.Stdout = stdout }()
	logger.InitLogger()
}

func init() {
	rootCmd.AddCommand(newScrapeCmd())
}
