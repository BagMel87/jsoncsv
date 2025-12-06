# JSON <-> CSV Converter

A robust, streaming command-line tool written in Go to convert between JSON and CSV formats. Designed to handle large files efficiently with low memory usage.

## Features
- **Stream Processing**: Converts files line-by-line (or object-by-object) to support files larger than available RAM.
- **Bi-directional**: Supports both JSON to CSV and CSV to JSON.
- **Cross-Platform**: Runs on Windows, Linux, and macOS.

## Installation / Build

Prerequisites: [Go](https://go.dev/) installed.

1. Clone or download this project.
2. Navigate to the project directory:
   ```bash
   cd jsoncsv
   ```
3. Build the binary for your system:

   **Windows (PowerShell)**:
   ```powershell
   go build -o jsoncsv.exe main.go
   ```

   **Linux / macOS**:
   ```bash
   go build -o jsoncsv main.go
   chmod +x jsoncsv
   ```

## Usage

### Convert JSON to CSV
```bash
./jsoncsv --json input.json --out output.csv
```

### Convert CSV to JSON
```bash
./jsoncsv --csv input.csv --out output.json
```

### Pipe Output to Stdout
Omitting `--out` will print to standard output, useful for piping to other tools.
```bash
./jsoncsv --csv data.csv | jq .
```

## Constraints
- **JSON Input**: Must be a JSON array of objects `[{...}, {...}]`.
- **JSON -> CSV Headers**: The headers are determined from the keys of the **first** object in the JSON array. Subsequent objects should align with this structure; keys absent in the first object but present later may be ignored depending on strictness (current implementation focuses on the first object's schema).
