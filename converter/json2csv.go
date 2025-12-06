package converter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"sort"
)

// JSONToCSV converts a JSON array stream to CSV.
// It assumes the input is a JSON array of objects.
// The headers are determined from the keys of the first object in the array.
func JSONToCSV(r io.Reader, w io.Writer) error {
	dec := json.NewDecoder(r)
	
	// Read open bracket
	t, err := dec.Token()
	if err != nil {
		return fmt.Errorf("error reading start token: %w", err)
	}
	
	delim, ok := t.(json.Delim)
	if !ok || delim != '[' {
		// If not an array, maybe it's just a single object?
		// For this tool, let's enforce array for consistency with "large files" expectation.
		return fmt.Errorf("expected JSON array start '[', got %v", t)
	}

	csvWriter := csv.NewWriter(w)
	defer csvWriter.Flush()

	var headers []string
	first := true

	for dec.More() {
		var obj map[string]interface{}
		if err := dec.Decode(&obj); err != nil {
			return fmt.Errorf("error decoding json object: %w", err)
		}

		if first {
			// Extract headers from first object
			for k := range obj {
				headers = append(headers, k)
			}
			sort.Strings(headers) // Sort for deterministic output
			
			if err := csvWriter.Write(headers); err != nil {
				return fmt.Errorf("error writing headers: %w", err)
			}
			first = false
		}

		record := make([]string, len(headers))
		for i, h := range headers {
			val := obj[h]
			if val == nil {
				record[i] = ""
				continue
			}
			// basic string conversion
			switch v := val.(type) {
			case string:
				record[i] = v
			case float64:
				// Format numbers without unnecessary decimals if integer
				if v == float64(int64(v)) {
					record[i] = fmt.Sprintf("%d", int64(v))
				} else {
					record[i] = fmt.Sprintf("%g", v) // %g removes trailing zeros
				}
			case bool:
				record[i] = fmt.Sprintf("%t", v)
			case nil:
				record[i] = ""
			default:
				// For complex types (arrays/objects), json stringify them or just %v
				// %v is usually safer for simple dump
				record[i] = fmt.Sprintf("%v", v)
			}
		}

		if err := csvWriter.Write(record); err != nil {
			return fmt.Errorf("error writing record: %w", err)
		}
	}

	// Read closing bracket
	t, err = dec.Token()
	if err != nil {
		return fmt.Errorf("error reading end token: %w", err)
	}
	delim, ok = t.(json.Delim)
	if !ok || delim != ']' {
		return fmt.Errorf("expected JSON array end ']', got %v", t)
	}

	return nil
}
