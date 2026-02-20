package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strings"

	"chain-lens/internal/analyzer"
	"chain-lens/internal/block"
)

// convertMSYSPath converts MSYS/Git Bash paths like /c/Users/... to C:\Users\...
func convertMSYSPath(path string) string {
	if runtime.GOOS != "windows" {
		return path
	}
	// Match /c/... or /d/... etc.
	re := regexp.MustCompile(`^/([a-zA-Z])/(.*)$`)
	if matches := re.FindStringSubmatch(path); matches != nil {
		drive := strings.ToUpper(matches[1])
		rest := strings.ReplaceAll(matches[2], "/", "\\")
		return drive + ":\\" + rest
	}
	return path
}

func main() {
	if len(os.Args) < 2 {
		writeError("INVALID_ARGS", "Usage: cli <fixture.json> or cli --block <blk.dat> <rev.dat> <xor.dat>")
		os.Exit(1)
	}

	// Block mode
	if os.Args[1] == "--block" {
		if len(os.Args) < 5 {
			writeError("INVALID_ARGS", "Block mode requires: --block <blk.dat> <rev.dat> <xor.dat>")
			os.Exit(1)
		}
		blkPath := convertMSYSPath(os.Args[2])
		revPath := convertMSYSPath(os.Args[3])
		xorPath := convertMSYSPath(os.Args[4])

		if err := block.ProcessBlockFiles(blkPath, revPath, xorPath); err != nil {
			writeError("BLOCK_ERROR", err.Error())
			os.Exit(1)
		}
		os.Exit(0)
	}

	// Single transaction mode
	fixturePath := convertMSYSPath(os.Args[1])

	if _, err := os.Stat(fixturePath); os.IsNotExist(err) {
		writeError("FILE_NOT_FOUND", fmt.Sprintf("Fixture file not found: %s", fixturePath))
		os.Exit(1)
	}

	result, err := analyzer.AnalyzeFixture(fixturePath)
	if err != nil {
		writeError("INVALID_TX", err.Error())
		os.Exit(1)
	}

	// Encode to JSON
	output, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		writeError("INTERNAL_ERROR", fmt.Sprintf("JSON encoding error: %s", err.Error()))
		os.Exit(1)
	}

	// Create out directory
	os.MkdirAll("out", 0755)

	// Write to out/<txid>.json
	outPath := fmt.Sprintf("out/%s.json", result.Txid)
	if err := os.WriteFile(outPath, output, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not write to %s: %s\n", outPath, err.Error())
	}

	// Print to stdout
	fmt.Println(string(output))
}

func writeError(code, message string) {
	errResult := map[string]interface{}{
		"ok": false,
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	}
	output, _ := json.Marshal(errResult)
	fmt.Println(string(output))
}
