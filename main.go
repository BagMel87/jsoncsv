package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"jsoncsv/converter"
)

func main() {
	jsonPath := flag.String("json", "", "Path to input JSON file")
	csvPath := flag.String("csv", "", "Path to input CSV file")
	outPath := flag.String("out", "", "Path to output file (optional, defaults to stdout)")
	flag.Parse()

	// Validation: Exactly one input source
	if (*jsonPath == "" && *csvPath == "") || (*jsonPath != "" && *csvPath != "") {
		printUsage("Please specify exactly one input file using either --json or --csv")
		os.Exit(1)
	}

	var err error
	var inFile *os.File
	var mode string // "json2csv" or "csv2json"

	// Open Input
	if *jsonPath != "" {
		mode = "json2csv"
		if inFile, err = os.Open(*jsonPath); err != nil {
			fail(fmt.Sprintf("Failed to open JSON file '%s': %v", *jsonPath, err))
		}
	} else {
		mode = "csv2json"
		if inFile, err = os.Open(*csvPath); err != nil {
			fail(fmt.Sprintf("Failed to open CSV file '%s': %v", *csvPath, err))
		}
	}
	defer inFile.Close()

	// Open Output
	var outFile *os.File
	if *outPath != "" {
		if outFile, err = os.Create(*outPath); err != nil {
			fail(fmt.Sprintf("Failed to create output file '%s': %v", *outPath, err))
		}
		defer outFile.Close()
	} else {
		outFile = os.Stdout
	}

	start := time.Now()

	// Convert
	if mode == "json2csv" {
		err = converter.JSONToCSV(inFile, outFile)
	} else {
		err = converter.CSVToJSON(inFile, outFile)
	}

	if err != nil {
		// Clean up output file if we created it and failed
		if *outPath != "" {
			outFile.Close()
			os.Remove(*outPath)
		}
		fail(fmt.Sprintf("Conversion failed: %v", err))
	}

	if *outPath != "" {
		fmt.Fprintf(os.Stderr, "Successfully converted in %v\nOutput saved to: %s\n", time.Since(start), *outPath)
	}
}

func fail(msg string) {
	fmt.Fprintf(os.Stderr, "Error: %s\n", msg)
	os.Exit(1)
}

func printUsage(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	fmt.Fprintln(os.Stderr, "\nUsage:")
	flag.PrintDefaults()
}
