package framework

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestScan_SingleFile(t *testing.T) {
	// Create temp file
	dir := t.TempDir()
	f := filepath.Join(dir, "app.js")
	content := `const express = require('express');
const app = express();
app.get('/users', listUsers);
app.post('/users', createUser);
`
	if err := os.WriteFile(f, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := Scan(ScanConfig{
		Paths:     []string{f},
		Recursive: false,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Routes) != 2 {
		t.Errorf("expected 2 routes, got %d", len(result.Routes))
	}
	if result.Files != 1 {
		t.Errorf("expected 1 file, got %d", result.Files)
	}
}

func TestScan_Directory(t *testing.T) {
	dir := t.TempDir()
	content := `const express = require('express');
const app = express();
app.get('/a', handler);
`
	if err := os.WriteFile(filepath.Join(dir, "a.js"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.js"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := Scan(ScanConfig{
		Paths:     []string{dir},
		Recursive: false,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Routes) != 2 {
		t.Errorf("expected 2 routes, got %d", len(result.Routes))
	}
	if result.Files != 2 {
		t.Errorf("expected 2 files, got %d", result.Files)
	}
}

func TestScan_RecursiveDirectory(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}

	content := `const express = require('express');
const app = express();
app.get('/a', handler);
`
	if err := os.WriteFile(filepath.Join(dir, "a.js"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "b.js"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := Scan(ScanConfig{
		Paths:     []string{dir},
		Recursive: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Routes) != 2 {
		t.Errorf("expected 2 routes, got %d", len(result.Routes))
	}
}

func TestScan_SkipsNodeModules(t *testing.T) {
	dir := t.TempDir()
	nm := filepath.Join(dir, "node_modules", "pkg")
	if err := os.MkdirAll(nm, 0755); err != nil {
		t.Fatal(err)
	}

	content := `const express = require('express');
const app = express();
app.get('/a', handler);
`
	if err := os.WriteFile(filepath.Join(dir, "a.js"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nm, "b.js"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := Scan(ScanConfig{
		Paths:     []string{dir},
		Recursive: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Routes) != 1 {
		t.Errorf("expected 1 route (node_modules skipped), got %d", len(result.Routes))
	}
}

func TestScan_SkipsHiddenDirs(t *testing.T) {
	dir := t.TempDir()
	hidden := filepath.Join(dir, ".git")
	if err := os.MkdirAll(hidden, 0755); err != nil {
		t.Fatal(err)
	}

	content := `const express = require('express');
const app = express();
app.get('/a', handler);
`
	if err := os.WriteFile(filepath.Join(hidden, "a.js"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := Scan(ScanConfig{
		Paths:     []string{dir},
		Recursive: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Routes) != 0 {
		t.Errorf("expected 0 routes (hidden dir skipped), got %d", len(result.Routes))
	}
}

func TestScan_ForceFramework(t *testing.T) {
	dir := t.TempDir()
	// Content without framework indicators
	content := `app.get('/users', listUsers);`
	if err := os.WriteFile(filepath.Join(dir, "routes.js"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := Scan(ScanConfig{
		Paths:     []string{filepath.Join(dir, "routes.js")},
		Framework: "express",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Routes) != 1 {
		t.Errorf("expected 1 route with forced framework, got %d", len(result.Routes))
	}
}

func TestScan_UnknownFramework(t *testing.T) {
	_, err := Scan(ScanConfig{
		Paths:     []string{"."},
		Framework: "unknown",
	})
	if err == nil {
		t.Error("expected error for unknown framework")
	}
}

func TestScan_ExtensionFilter(t *testing.T) {
	dir := t.TempDir()
	content := `const express = require('express');
const app = express();
app.get('/a', handler);
`
	if err := os.WriteFile(filepath.Join(dir, "a.js"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.ts"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := Scan(ScanConfig{
		Paths:      []string{dir},
		Extensions: []string{".js"},
		Recursive:  false,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Files != 1 {
		t.Errorf("expected 1 file (.js only), got %d", result.Files)
	}
}

func TestScan_NonexistentPath(t *testing.T) {
	result, err := Scan(ScanConfig{
		Paths: []string{"/nonexistent/path/xyz"},
	})
	if err != nil {
		t.Fatalf("unexpected hard error: %v", err)
	}
	if len(result.Errors) == 0 {
		t.Error("expected parse error for nonexistent path")
	}
}

func TestScan_GlobPattern(t *testing.T) {
	dir := t.TempDir()
	content := `const express = require('express');
const app = express();
app.get('/a', handler);
`
	if err := os.WriteFile(filepath.Join(dir, "routes.js"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "other.txt"), []byte("not code"), 0644); err != nil {
		t.Fatal(err)
	}

	pattern := filepath.Join(dir, "*.js")
	result, err := Scan(ScanConfig{
		Paths: []string{pattern},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Files != 1 {
		t.Errorf("expected 1 file from glob, got %d", result.Files)
	}
}

func TestMatchesExtensions_Default(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"main.go", true},
		{"app.js", true},
		{"app.ts", true},
		{"main.py", true},
		{"readme.md", false},
		{"data.json", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if got := matchesExtensions(tt.path, nil); got != tt.want {
				t.Errorf("matchesExtensions(%q, nil) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestMatchesExtensions_Custom(t *testing.T) {
	exts := []string{".go"}
	if !matchesExtensions("main.go", exts) {
		t.Error("expected .go to match")
	}
	if matchesExtensions("app.js", exts) {
		t.Error("expected .js to not match")
	}
}

func TestMatchesExtensions_WithoutDot(t *testing.T) {
	exts := []string{"go"}
	if !matchesExtensions("main.go", exts) {
		t.Error("expected go (without dot) to match")
	}
}

func TestContainsGlob(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"*.js", true},
		{"src/**/*.go", true},
		{"src/main.go", false},
		{"test[0-9].js", true},
		{"file?.txt", true},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if got := containsGlob(tt.path); got != tt.want {
				t.Errorf("containsGlob(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestDedup(t *testing.T) {
	files := []string{"a.go", "b.go", "a.go", "c.go", "b.go"}
	result := dedup(files)
	if len(result) != 3 {
		t.Errorf("expected 3 unique files, got %d", len(result))
	}
}

func TestScan_EmptyPaths(t *testing.T) {
	result, err := Scan(ScanConfig{
		Paths: []string{},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Files != 0 {
		t.Errorf("expected 0 files, got %d", result.Files)
	}
}

func TestScan_NonRecursive(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}

	content := `const express = require('express');
const app = express();
app.get('/a', handler);
`
	if err := os.WriteFile(filepath.Join(dir, "a.js"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "b.js"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := Scan(ScanConfig{
		Paths:     []string{dir},
		Recursive: false,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Files != 1 {
		t.Errorf("expected 1 file (non-recursive), got %d", result.Files)
	}
}

func TestScan_SkipsVendor(t *testing.T) {
	dir := t.TempDir()
	vendor := filepath.Join(dir, "vendor")
	if err := os.MkdirAll(vendor, 0755); err != nil {
		t.Fatal(err)
	}

	content := `package main
import "github.com/gin-gonic/gin"
func main() { r := gin.Default(); r.GET("/a", h) }
`
	if err := os.WriteFile(filepath.Join(vendor, "dep.go"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := Scan(ScanConfig{
		Paths:     []string{dir},
		Recursive: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Routes) != 0 {
		t.Errorf("expected 0 routes (vendor skipped), got %d", len(result.Routes))
	}
}

func TestScan_WindowsPathHandling(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows-only test")
	}
	dir := t.TempDir()
	content := `const express = require('express');
const app = express();
app.get('/a', handler);
`
	if err := os.WriteFile(filepath.Join(dir, "routes.js"), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// Use forward slashes on Windows
	result, err := Scan(ScanConfig{
		Paths: []string{filepath.ToSlash(filepath.Join(dir, "routes.js"))},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Routes) != 1 {
		t.Errorf("expected 1 route, got %d", len(result.Routes))
	}
}
