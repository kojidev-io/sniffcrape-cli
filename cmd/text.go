package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"

	"github.com/PradnyaKuswara/sniffcrape-cli/internal/services"
)

// encodeText writes every result in full, grouped into sections for people to
// read. The issues come first so they are not buried under the long lists.
func encodeText(w io.Writer, results []*services.ScrapeResultResponse) error {
	var text strings.Builder
	line := strings.Repeat("=", 70)

	section := func(title string, items []string) {
		fmt.Fprintf(&text, "\n%s\n", title)
		if len(items) == 0 {
			text.WriteString("  -\n")
		}
		for _, item := range items {
			fmt.Fprintf(&text, "  %s\n", printable(item))
		}
	}
	list := func(name string, items []string) {
		section(fmt.Sprintf("%s (%d)", name, len(items)), items)
	}
	fields := func(name string, pairs ...[2]string) {
		items := make([]string, len(pairs))
		for i, pair := range pairs {
			value := pair[1]
			if value == "" {
				value = "-"
			}
			items[i] = fmt.Sprintf("%-13s : %s", pair[0], value)
		}
		section(name, items)
	}

	for i, r := range results {
		if i > 0 {
			text.WriteString("\n")
		}
		fmt.Fprintf(&text, "%s\n%s   %d   %d ms\n%s\n", line, printable(r.Url), r.StatusCode, r.ResponseTimeMs, line)

		list("ISSUES", r.Issues)
		fields("PAGE",
			[2]string{"Title", r.Title},
			[2]string{"Description", r.Description},
			[2]string{"Keywords", r.Keywords},
			[2]string{"Author", r.Author},
			[2]string{"Language", r.Lang},
			[2]string{"Charset", r.Charset},
			[2]string{"Viewport", r.Viewport},
			[2]string{"Robots", r.Robots},
			[2]string{"Canonical", r.Canonical},
			[2]string{"Final URL", r.FinalUrl},
		)
		fields("SOCIAL PREVIEW",
			[2]string{"OG title", r.OgTitle},
			[2]string{"OG desc", r.OgDesc},
			[2]string{"OG image", r.OgImage},
			[2]string{"OG URL", r.OgUrl},
			[2]string{"Twitter card", r.TwCard},
			[2]string{"Twitter title", r.TwTitle},
			[2]string{"Twitter desc", r.TwDesc},
			[2]string{"Twitter image", r.TwImage},
		)

		var headings []string
		for level, values := range [][]string{r.H1, r.H2, r.H3} {
			for _, value := range values {
				headings = append(headings, fmt.Sprintf("H%d  %s", level+1, value))
			}
		}
		list("HEADINGS", headings)

		images := make([]string, len(r.Images))
		for i, image := range r.Images {
			images[i] = image
			if slices.Contains(r.ImagesMissingAlt, image) {
				images[i] += "   [no alt]"
			}
		}
		list("IMAGES", images)
		list("INTERNAL LINKS", r.InternalLinks)
		list("EXTERNAL LINKS", r.ExternalLinks)

		// mailto:, tel: and similar links are in neither list above.
		var other []string
		for _, link := range r.Links {
			if !slices.Contains(r.InternalLinks, link) && !slices.Contains(r.ExternalLinks, link) {
				other = append(other, link)
			}
		}
		list("OTHER LINKS", other)
		list("SCRIPTS", r.Scripts)
		list("FAVICONS", r.Favicons)

		var blocks []string
		for _, block := range r.JSONLD {
			var indented bytes.Buffer
			if err := json.Indent(&indented, block, "", "  "); err != nil {
				return err
			}
			// Split first: printable would drop the line breaks.
			blocks = append(blocks, strings.Split(indented.String(), "\n")...)
		}
		section(fmt.Sprintf("JSON-LD (%d)", len(r.JSONLD)), blocks)
	}
	_, err := io.WriteString(w, text.String())
	return err
}

// printable drops control characters, so a scraped page cannot send escape
// sequences to the terminal.
func printable(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, value)
}
