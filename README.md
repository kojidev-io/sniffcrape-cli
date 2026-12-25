<div align="center">

<img src="docs/icon.svg" alt="sniffcrape-cli icon" width="128" height="128">

<h1>sniffcrape-cli</h1>

<p>A command-line SEO audit and scraping tool.<br>Give it URLs, get structured data and a list of problems to fix.</p>

</div>

![sniffcrape-cli scraping go.dev and listing its SEO issues](docs/screenshot.png)

## 📦 Features

- 🔍 **SEO audit**: reports missing or weak titles, descriptions, headings, alt text and more
- 🏷️ **Page data**: meta tags, Open Graph, Twitter Card, H1–H3, images, links, favicons, scripts and JSON-LD
- 🕸️ **Crawling**: audit a whole website and find broken internal links
- ⚡ **Bulk scraping**: many URLs in parallel, from flags or a file
- 📁 **JSON or CSV**: print to stdout or save to a file

## 🚀 Installation

### Download a release

Download the file for your system from the [Releases](https://github.com/PradnyaKuswara/sniffcrape-cli/releases) page:

| System (x86-64) | File |
|---|---|
| Windows | `sniffcrape-cli.exe` |
| Linux | `sniffcrape-cli-linux` |
| macOS | `sniffcrape-cli-mac` |

On Linux and macOS, make it executable and give it the short name used below:

```bash
chmod +x sniffcrape-cli-linux            # or sniffcrape-cli-mac
mv sniffcrape-cli-linux sniffcrape-cli
./sniffcrape-cli -h
```

On Windows, run it from the folder you downloaded it to:

```powershell
.\sniffcrape-cli.exe -h
```

### Build from source

Requires [Go](https://go.dev/dl/) 1.24 or newer. In the repository folder:

```bash
go build .
```

## 🧰 Usage

The examples assume `sniffcrape-cli` is on your `PATH`. Otherwise use `./sniffcrape-cli`, or `.\sniffcrape-cli.exe` on Windows.

```bash
# One URL, full result on screen
sniffcrape-cli scrape -u https://example.com

# Full data as JSON on screen
sniffcrape-cli scrape -u https://example.com --format json

# Save as CSV
sniffcrape-cli scrape -u https://example.com -o result.csv

# Several URLs
sniffcrape-cli scrape -u https://example.com -u https://example.org

# URLs from a file
sniffcrape-cli scrape -f urls.txt --concurrency 10 -o results.json
```

`urls.txt` holds one URL per line. Blank lines and lines starting with `#` are ignored.

| Flag | Default | Description |
|---|---|---|
| `-u`, `--url` | | URL to scrape, repeatable |
| `-f`, `--file` | | File with one URL per line |
| `-o`, `--output` | stdout | Output file |
| `--format` | `text` on screen, else from `--output` | `text`, `json` or `csv` |
| `--concurrency` | `5` | URLs scraped at the same time |
| `--timeout` | `15s` | Request timeout |
| `--user-agent` | `sniffcrape-cli/1.0 (...)` | User-Agent header |

At least one of `--url` or `--file` is required.

### Crawl a whole website

```bash
sniffcrape-cli crawl https://example.com -o audit.csv
sniffcrape-cli crawl example.com --max-pages 200
```

`crawl` starts at one address, follows the internal links and audits every HTML page it finds. Links that fail are logged with the page that links to them, and make the command exit with a non-zero status. It takes the same flags as `scrape` except `--url` and `--file`, plus:

| Flag | Default | Description |
|---|---|---|
| `--max-pages` | `50` | Stop after requesting this many URLs |

The JSON output of `crawl` is always a list. `crawl` does not read `robots.txt`, so use it on websites you own or may audit.

### Help

```bash
sniffcrape-cli -h
sniffcrape-cli scrape -h
sniffcrape-cli crawl -h
```

## 📄 Output

On screen, every result is shown in full, grouped into sections. The beginning looks like this:

```text
======================================================================
https://go.dev   200   442 ms
======================================================================

ISSUES (2)
  og:image is missing
  8 image(s) without an alt attribute

PAGE
  Title         : The Go Programming Language
  Description   : Go is an open source programming language that makes it simple to build secure, scalable systems.
  Language      : en
  ...
```

The other sections are social preview tags, headings, images, internal, external and other links, scripts, favicons and JSON-LD.

`--format json`, or saving to a `.json` or `.csv` file, gives all the data. A shortened JSON result:

```json
{
  "title": "Example Domain",
  "url": "https://example.com",
  "status_code": 200,
  "lang": "en",
  "issues": [
    "meta description is missing",
    "h1 is missing",
    "canonical link is missing",
    "og:image is missing"
  ]
}
```

| Fields | Content |
|---|---|
| `issues` | Missing or too long title and description, h1 count, missing canonical, lang, viewport or `og:image`, images without `alt`, `noindex`, invalid JSON-LD |
| `status_code`, `final_url`, `response_time_ms` | HTTP status, URL after redirects, total fetch time |
| `title`, `description`, `keywords`, `canonical`, `robots`, `viewport`, `charset`, `author`, `lang` | Page metadata |
| `og_*`, `twitter_*` | Social preview tags |
| `h1`, `h2`, `h3` | Headings |
| `images`, `images_missing_alt` | All images, and those with no `alt` attribute |
| `links`, `internal_links`, `external_links` | All links, and web links split by host |
| `favicons`, `scripts` | Icons and external scripts |
| `json_ld` | Structured data blocks, such as product price and rating |

- A `.txt` output file gets the same layout as the screen.
- JSON is a single object for one `--url`, and a list when `--file` or several URLs are given.
- CSV has one row per URL. List fields are joined with ` | `, and cells that a spreadsheet would read as a formula are prefixed with `'`.
- Logs go to stderr and to `storage/logs/app.log`, so stdout can be redirected or piped (add `--format json` to pipe JSON).
- A URL that answers with an HTTP error is reported as failed. If some URLs fail, the others are still written and the command exits with a non-zero status. If all fail, nothing is written.

## ⚠️ Limitations

- JavaScript is not executed, so content rendered in the browser is not seen.
- `scrape` reads only the URLs you give. Use `crawl` to follow links.
- `crawl` checks internal links only, not external links or files.

## License

© 2026 kojidev-io. All rights reserved.
