package converter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
)

// CSVToJSON converts a CSV stream to JSON.
// It outputs a JSON array of objects, where keys are the CSV headers.
func CSVToJSON(r io.Reader, w io.Writer) error {
	csvReader := csv.NewReader(r)

	// Read header row
	headers, err := csvReader.Read()
	if err != nil {
		if err == io.EOF {
			return fmt.Errorf("empty csv file")
		}
		return fmt.Errorf("error reading csv headers: %w", err)
	}

	// Start JSON array
	if _, err := w.Write([]byte("[")); err != nil {
		return err
	}

	first := true
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ") // Optional: pretty print takes more space but is "human-readable"

	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("error reading csv record: %w", err)
		}

		// Map record to dict
		obj := make(map[string]string)
		for i, h := range headers {
			if i < len(record) {
				obj[h] = record[i]
			}
		}

		if !first {
			if _, err := w.Write([]byte(",\n")); err != nil { // Add newline for readability if indenting
				return err
			}
		} else {
			if _, err := w.Write([]byte("\n")); err != nil {
				return err
			}
		}
		first = false

		if err := enc.Encode(obj); err != nil {
			return fmt.Errorf("error encoding json object: %w", err)
		}
	}

	if _, err := w.Write([]byte("]")); err != nil {
		return err
	}

	return nil
}
