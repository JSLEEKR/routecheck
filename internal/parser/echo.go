package parser

import (
	"regexp"
	"strings"
)

// EchoParser extracts route definitions from Echo (Go) source files.
type EchoParser struct{}

// Name returns "echo".
func (p *EchoParser) Name() string { return "echo" }

// echoPatterns matches Echo route definitions like:
//
//	e.GET("/users", listUsers)
//	g.POST("/items/:id", createItem)
//	e.Any("/health", healthCheck)
var echoPatterns = []*regexp.Regexp{
	// e.GET("/path", handler)
	regexp.MustCompile(`(\w+)\s*\.\s*(GET|POST|PUT|DELETE|PATCH|HEAD|OPTIONS|Any|Add)\s*\(\s*"([^"]+)"`),
}

// echoGroupPattern matches Echo group definitions:
//
//	api := e.Group("/api")
//	v1 := api.Group("/v1")
var echoGroupPattern = regexp.MustCompile(`(\w+)\s*:?=\s*(\w+)\.Group\s*\(\s*"([^"]+)"`)

// Parse extracts routes from Echo source code.
func (p *EchoParser) Parse(filename string, content []byte) ParseResult {
	var result ParseResult
	lines := strings.Split(string(content), "\n")

	// First pass: build group prefix map
	groups := make(map[string]string)
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "//") {
			continue
		}

		m := echoGroupPattern.FindStringSubmatch(line)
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

		for _, pat := range echoPatterns {
			matches := pat.FindAllStringSubmatch(line, -1)
			for _, m := range matches {
				receiver := m[1]
				method := strings.ToUpper(m[2])
				routePath := m[3]

				if method == "ANY" {
					method = "ALL"
				}
				if method == "ADD" {
					method = "ALL"
				}

				// Apply group prefix
				fullPath := routePath
				if prefix, ok := groups[receiver]; ok {
					fullPath = prefix + routePath
				}

				handler := extractEchoHandler(line, m[0])

				result.Routes = append(result.Routes, Route{
					Method:    method,
					Pattern:   normalizeEchoPattern(fullPath),
					Handler:   handler,
					File:      filename,
					Line:      lineNum,
					Framework: "echo",
				})
			}
		}
	}

	return result
}

// Pre-compiled patterns for Echo normalization and handler extraction.
var (
	echoParamPattern   = regexp.MustCompile(`:([a-zA-Z_]\w*)`)
	echoWildPattern    = regexp.MustCompile(`\*([a-zA-Z_]\w*)`)
	echoHandlerPattern = regexp.MustCompile(`\s*,\s*([a-zA-Z_][\w.]*(?:\.\w+)*)`)
)

// normalizeEchoPattern converts Echo params to canonical form.
// :id -> {id}, *path -> {path}
func normalizeEchoPattern(pattern string) string {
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
	pattern = echoParamPattern.ReplaceAllString(pattern, "{$1}")

	// *param -> {param}
	pattern = echoWildPattern.ReplaceAllString(pattern, "{$1}")

	return pattern
}

// extractEchoHandler extracts handler name from Echo route definition.
func extractEchoHandler(line, matchPrefix string) string {
	idx := strings.Index(line, matchPrefix)
	if idx < 0 {
		return ""
	}
	rest := line[idx+len(matchPrefix):]
	m := echoHandlerPattern.FindStringSubmatch(rest)
	if len(m) > 1 {
		return m[1]
	}
	return ""
}

// DetectEcho checks if the file content looks like Echo framework code.
func DetectEcho(content []byte) bool {
	s := string(content)
	indicators := []string{
		`"github.com/labstack/echo"`,
		`"github.com/labstack/echo/v4"`,
		"echo.New()",
	}
	for _, ind := range indicators {
		if strings.Contains(s, ind) {
			return true
		}
	}
	return false
}
