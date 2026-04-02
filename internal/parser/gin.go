package parser

import (
	"regexp"
	"strings"
)

// GinParser extracts route definitions from Gin (Go) source files.
type GinParser struct{}

// Name returns "gin".
func (p *GinParser) Name() string { return "gin" }

// ginPatterns matches Gin route definitions like:
//
//	r.GET("/users", listUsers)
//	group.POST("/items/:id", createItem)
//	router.Any("/health", healthCheck)
var ginPatterns = []*regexp.Regexp{
	// variable.METHOD("path", handler) — standard methods + Any
	regexp.MustCompile(`(\w+)\s*\.\s*(GET|POST|PUT|DELETE|PATCH|HEAD|OPTIONS|Any)\s*\(\s*"([^"]+)"`),
	// variable.Handle("METHOD", "path", handler) — Handle takes method as first arg
	regexp.MustCompile(`(\w+)\s*\.\s*Handle\s*\(\s*"([^"]+)"\s*,\s*"([^"]+)"`),
}

// ginGroupPattern matches route group definitions:
//
//	api := r.Group("/api")
//	v1 := api.Group("/v1")
var ginGroupPattern = regexp.MustCompile(`(\w+)\s*:?=\s*(\w+)\.Group\s*\(\s*"([^"]+)"`)

// Parse extracts routes from Gin source code.
func (p *GinParser) Parse(filename string, content []byte) ParseResult {
	var result ParseResult
	lines := strings.Split(string(content), "\n")

	// First pass: build group prefix map
	groups := make(map[string]string) // variable name -> accumulated prefix
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") {
			continue
		}

		m := ginGroupPattern.FindStringSubmatch(line)
		if m != nil {
			varName := m[1]
			parentVar := m[2]
			groupPath := m[3]

			prefix := ""
			if p, ok := groups[parentVar]; ok {
				prefix = p
			}
			groups[varName] = prefix + groupPath
		}
	}

	// Second pass: extract routes
	for i, line := range lines {
		lineNum := i + 1
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "//") {
			continue
		}

		for _, pat := range ginPatterns {
			matches := pat.FindAllStringSubmatch(line, -1)
			for _, m := range matches {
				receiver := m[1]
				method := strings.ToUpper(m[2])
				routePath := m[3]

				if method == "ANY" {
					method = "ALL"
				}

				// Apply group prefix
				fullPath := routePath
				if prefix, ok := groups[receiver]; ok {
					fullPath = prefix + routePath
				}

				// Extract handler (next argument after path)
				handler := extractGinHandler(line, m[0])

				result.Routes = append(result.Routes, Route{
					Method:    method,
					Pattern:   normalizeGinPattern(fullPath),
					Handler:   handler,
					File:      filename,
					Line:      lineNum,
					Framework: "gin",
				})
			}
		}
	}

	return result
}

// Pre-compiled patterns for Gin normalization and handler extraction.
var (
	ginParamPattern   = regexp.MustCompile(`:([a-zA-Z_]\w*)`)
	ginWildPattern    = regexp.MustCompile(`\*([a-zA-Z_]\w*)`)
	ginHandlerPattern = regexp.MustCompile(`\s*,\s*([a-zA-Z_][\w.]*(?:\.\w+)*)`)
)

// normalizeGinPattern converts Gin params to canonical form.
// :id -> {id}, *filepath -> {filepath}
func normalizeGinPattern(pattern string) string {
	if !strings.HasPrefix(pattern, "/") {
		pattern = "/" + pattern
	}

	if len(pattern) > 1 && strings.HasSuffix(pattern, "/") {
		pattern = strings.TrimRight(pattern, "/")
	}
	if pattern == "" {
		pattern = "/"
	}

	// :param -> {param}
	pattern = ginParamPattern.ReplaceAllString(pattern, "{$1}")

	// *param -> {param} (wildcard/catch-all)
	pattern = ginWildPattern.ReplaceAllString(pattern, "{$1}")

	return pattern
}

// extractGinHandler extracts the handler function name from a Gin route line.
func extractGinHandler(line, matchPrefix string) string {
	idx := strings.Index(line, matchPrefix)
	if idx < 0 {
		return ""
	}
	rest := line[idx+len(matchPrefix):]

	m := ginHandlerPattern.FindStringSubmatch(rest)
	if len(m) > 1 {
		return m[1]
	}
	return ""
}

// DetectGin checks if the file content looks like Gin framework code.
func DetectGin(content []byte) bool {
	s := string(content)
	indicators := []string{
		`"github.com/gin-gonic/gin"`,
		"gin.Default()",
		"gin.New()",
	}
	for _, ind := range indicators {
		if strings.Contains(s, ind) {
			return true
		}
	}
	return false
}
