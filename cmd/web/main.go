package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strings"

	"chain-lens/internal/analyzer"
	"chain-lens/internal/block"
	"chain-lens/internal/types"
)

//go:embed web/*
var webContent embed.FS

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	mux := http.NewServeMux()

	// API endpoints
	mux.HandleFunc("/api/health", handleHealth)
	mux.HandleFunc("/api/analyze", handleAnalyze)
	mux.HandleFunc("/api/analyze-block", handleAnalyzeBlock)

	// Serve fixture files from the project's fixtures directory
	mux.Handle("/fixtures/", http.StripPrefix("/fixtures/", http.FileServer(http.Dir("fixtures"))))

	// Try to serve React build from frontend/dist, fallback to embedded web
	reactDistPath := "frontend/dist"
	if _, err := os.Stat(reactDistPath); err == nil {
		// React build exists, serve static files
		fs := http.Dir(reactDistPath)
		mux.Handle("/", http.FileServer(fs))
		// Also serve index.html for SPA fallback
		mux.HandleFunc("/index.html", func(w http.ResponseWriter, r *http.Request) {
			http.ServeFile(w, r, reactDistPath+"/index.html")
		})
	} else {
		// Fall back to embedded web directory
		webFS, err := fs.Sub(webContent, "web")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating sub-filesystem: %v\n", err)
			os.Exit(1)
		}
		mux.Handle("/", http.FileServer(http.FS(webFS)))
	}

	addr := fmt.Sprintf("127.0.0.1:%s", port)
	fmt.Printf("http://%s\n", addr)

	if err := http.ListenAndServe(addr, withCORS(mux)); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}

// handleSPA serves a Single Page Application, serving index.html for non-file routes
func handleSPA(fs http.FileSystem) http.HandlerFunc {
	fileServer := http.FileServer(fs)
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		// API routes should not be handled here
		if strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/fixtures/") {
			http.NotFound(w, r)
			return
		}

		// Try to serve the requested file
		f, err := fs.Open(path)
		if err != nil {
			// File doesn't exist, serve index.html for SPA routing
			index, err := fs.Open("index.html")
			if err != nil {
				http.NotFound(w, r)
				return
			}
			index.Close()
			r.URL.Path = "/"
		} else {
			f.Close()
		}
		fileServer.ServeHTTP(w, r)
	}
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func handleAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeJSONError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Use POST")
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "READ_ERROR", err.Error())
		return
	}
	defer r.Body.Close()

	var fixture types.Fixture
	if err := json.Unmarshal(body, &fixture); err != nil {
		writeJSONError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}

	result, err := analyzer.AnalyzeTransaction(fixture)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "ANALYSIS_ERROR", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func handleAnalyzeBlock(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeJSONError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Use POST")
		return
	}

	// Parse multipart form (max 256MB)
	if err := r.ParseMultipartForm(256 << 20); err != nil {
		writeJSONError(w, http.StatusBadRequest, "PARSE_ERROR", err.Error())
		return
	}

	// Save uploaded files to temp dir
	tmpDir, err := os.MkdirTemp("", "chainlens-block-*")
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "TEMP_ERROR", err.Error())
		return
	}
	defer os.RemoveAll(tmpDir)

	saveFile := func(field, path string) error {
		f, _, err := r.FormFile(field)
		if err != nil {
			return fmt.Errorf("missing %s: %w", field, err)
		}
		defer f.Close()
		out, err := os.Create(path)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, f)
		return err
	}

	blkPath := tmpDir + "/blk.dat"
	revPath := tmpDir + "/rev.dat"
	xorPath := tmpDir + "/xor.dat"

	for field, path := range map[string]string{
		"blk": blkPath,
		"rev": revPath,
		"xor": xorPath,
	} {
		if err := saveFile(field, path); err != nil {
			writeJSONError(w, http.StatusBadRequest, "UPLOAD_ERROR", err.Error())
			return
		}
	}

	// Create out/ directory in tmpDir for block results
	outDir := tmpDir + "/out"
	os.MkdirAll(outDir, 0755)

	// Use the block processor
	origDir, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(origDir)
	os.MkdirAll("out", 0755)

	if err := block.ProcessBlockFiles(blkPath, revPath, xorPath); err != nil {
		writeJSONError(w, http.StatusBadRequest, "BLOCK_ERROR", err.Error())
		return
	}

	// Read and return all output JSON files
	entries, _ := os.ReadDir("out")
	var results []json.RawMessage
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".json") {
			data, err := os.ReadFile("out/" + entry.Name())
			if err == nil {
				results = append(results, json.RawMessage(data))
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok":     true,
		"blocks": results,
	})
}

func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"ok": false,
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
