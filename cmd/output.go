package cmd

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"github.com/PradnyaKuswara/sniffcrape-cli/internal/services"
)

const (
	formatJSON = "json"
	formatCSV  = "csv"
	formatText = "text"
)

// resolveFormat picks the format: the flag first, then the output file
// extension. Without either, the terminal gets the readable summary.
func resolveFormat(format, output string) (string, error) {
	switch format = strings.ToLower(format); format {
	case formatJSON, formatCSV, formatText:
		return format, nil
	case "":
		switch ext := strings.ToLower(filepath.Ext(output)); {
		case ext == ".csv":
			return formatCSV, nil
		case ext == ".txt" || output == "":
			return formatText, nil
		}
		return formatJSON, nil
	}
	return "", errors.New("--format must be text, json or csv")
}

func encodeResults(w io.Writer, format string, results []*services.ScrapeResultResponse, asList bool) error {
	if format == formatText {
		return encodeText(w, results)
	}
	if format == formatCSV {
		return encodeCSV(w, results)
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false) // keep "&" in URLs readable
	if asList {
		return encoder.Encode(results)
	}
	return encoder.Encode(results[0])
}

// encodeCSV writes one row per result, with the JSON field names as header.
// List fields are joined with " | ", JSON-LD blocks become one JSON array.
func encodeCSV(w io.Writer, results []*services.ScrapeResultResponse) error {
	writer := csv.NewWriter(w)
	fields := reflect.TypeOf(services.ScrapeResultResponse{})

	row := make([]string, fields.NumField())
	for i := range row {
		row[i] = fields.Field(i).Tag.Get("json")
	}
	if err := writer.Write(row); err != nil {
		return err
	}

	for _, result := range results {
		value := reflect.ValueOf(*result)
		for i := range row {
			switch v := value.Field(i).Interface().(type) {
			case string:
				row[i] = safeCell(v)
			case []string:
				row[i] = safeCell(strings.Join(v, " | "))
			case int:
				row[i] = strconv.Itoa(v)
			case int64:
				row[i] = strconv.FormatInt(v, 10)
			case []json.RawMessage:
				data, err := json.Marshal(v)
				if err != nil {
					return err
				}
				row[i] = string(data)
			default:
				return fmt.Errorf("unsupported field type %T", v)
			}
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

// safeCell stops spreadsheet apps from running scraped text as a formula.
func safeCell(value string) string {
	if value != "" && strings.ContainsRune("=+-@\t\r", rune(value[0])) {
		return "'" + value
	}
	return value
}

// writeFile replaces path only once the whole content has been written.
func writeFile(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".sniffcrape-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after a successful rename

	_, err = tmp.Write(data)
	if err = errors.Join(err, tmp.Chmod(0o644), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
