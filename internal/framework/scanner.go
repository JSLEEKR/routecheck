// Package framework provides file scanning and route collection.
package framework

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/JSLEEKR/routecheck/internal/parser"
)

// ScanConfig holds configuration for the file scanner.
type ScanConfig struct {
	// Paths are the files or directories to scan.
	Paths []string

	// Framework forces a specific framework parser (empty = auto-detect).
	Framework string

	// Extensions limits scanning to specific file extensions.
	Extensions []string

	// Recursive enables recursive directory scanning.
	Recursive bool
}

// ScanResult holds the combined output of scanning multiple files.
type ScanResult struct {
	Routes []parser.Route
	Errors []parser.ParseError
	Files  int
}

// Scan discovers and parses route definitions from the given paths.
func Scan(cfg ScanConfig) (ScanResult, error) {
	var result ScanResult
	var files []string

	for _, p := range cfg.Paths {
		// Normalize path separators
		p = filepath.FromSlash(p)

		// Check if it's a glob pattern
		if containsGlob(p) {
			matches, err := filepath.Glob(p)
			if err != nil {
				return result, fmt.Errorf("invalid glob pattern %q: %w", p, err)
			}
			files = append(files, matches...)
			continue
		}

		info, err := os.Stat(p)
		if err != nil {
			result.Errors = append(result.Errors, parser.ParseError{
				File:    p,
				Message: fmt.Sprintf("cannot access: %v", err),
			})
			continue
		}

		if info.IsDir() {
			dirFiles, err := scanDirectory(p, cfg.Recursive, cfg.Extensions)
			if err != nil {
				return result, fmt.Errorf("scanning directory %q: %w", p, err)
			}
			files = append(files, dirFiles...)
		} else {
			files = append(files, p)
		}
	}

	// Deduplicate files
	files = dedup(files)
	result.Files = len(files)

	// Parse each file
	var forcedParser parser.Parser
	if cfg.Framework != "" {
		forcedParser = parser.DetectFrameworkByName(cfg.Framework)
		if forcedParser == nil {
			return result, fmt.Errorf("unknown framework %q (supported: %s)",
				cfg.Framework, strings.Join(parser.SupportedFrameworks(), ", "))
		}
	}

	// maxFileSize limits individual file reads to 10MB to prevent OOM.
	const maxFileSize = 10 * 1024 * 1024

	for _, f := range files {
		// Check file size before reading
		info, err := os.Stat(f)
		if err != nil {
			result.Errors = append(result.Errors, parser.ParseError{
				File:    f,
				Message: fmt.Sprintf("cannot stat: %v", err),
			})
			continue
		}
		if info.Size() > maxFileSize {
			result.Errors = append(result.Errors, parser.ParseError{
				File:    f,
				Message: fmt.Sprintf("file too large (%d bytes, max %d)", info.Size(), maxFileSize),
			})
			continue
		}

		content, err := os.ReadFile(f)
		if err != nil {
			result.Errors = append(result.Errors, parser.ParseError{
				File:    f,
				Message: fmt.Sprintf("cannot read: %v", err),
			})
			continue
		}

		var p parser.Parser
		if forcedParser != nil {
			p = forcedParser
		} else {
			p = parser.DetectFramework(f, content)
		}

		if p == nil {
			continue // not a recognized framework file
		}

		pr := p.Parse(f, content)
		result.Routes = append(result.Routes, pr.Routes...)
		result.Errors = append(result.Errors, pr.Errors...)
	}

	return result, nil
}

// scanDirectory recursively finds source files in a directory.
func scanDirectory(dir string, recursive bool, extensions []string) ([]string, error) {
	var files []string

	if !recursive {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			f := filepath.Join(dir, e.Name())
			if matchesExtensions(f, extensions) {
				files = append(files, f)
			}
		}
		return files, nil
	}

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip inaccessible paths
		}

		// Skip hidden directories and common noise
		if info.IsDir() {
			base := filepath.Base(path)
			if strings.HasPrefix(base, ".") || base == "node_modules" || base == "vendor" || base == "__pycache__" {
				return filepath.SkipDir
			}
			return nil
		}

		if matchesExtensions(path, extensions) {
			files = append(files, path)
		}
		return nil
	})

	return files, err
}

// matchesExtensions checks if a file matches the allowed extensions.
// If extensions is empty, check against all supported extensions.
func matchesExtensions(path string, extensions []string) bool {
	ext := strings.ToLower(filepath.Ext(path))

	if len(extensions) > 0 {
		for _, e := range extensions {
			if !strings.HasPrefix(e, ".") {
				e = "." + e
			}
			if ext == strings.ToLower(e) {
				return true
			}
		}
		return false
	}

	// Default: all source extensions we can parse
	supported := []string{".go", ".js", ".ts", ".mjs", ".cjs", ".py"}
	for _, s := range supported {
		if ext == s {
			return true
		}
	}
	return false
}

func containsGlob(path string) bool {
	return strings.ContainsAny(path, "*?[")
}

func dedup(files []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, f := range files {
		abs, err := filepath.Abs(f)
		if err != nil {
			abs = f
		}
		if !seen[abs] {
			seen[abs] = true
			result = append(result, f)
		}
	}
	return result
}
