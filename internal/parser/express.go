package parser

import (
	"regexp"
	"strings"
)

// ExpressParser extracts route definitions from Express.js source files.
type ExpressParser struct{}

// Name returns "express".
func (p *ExpressParser) Name() string { return "express" }

// expressPatterns matches Express route definitions like:
//
//	app.get('/users', handler)
//	router.post("/items/:id", controller.create)
//	app.use('/api', middleware)
var expressPatterns = []*regexp.Regexp{
	// app.METHOD('path', ...) or router.METHOD('path', ...)
	regexp.MustCompile(`(?:app|router)\s*\.\s*(get|post|put|delete|patch|head|options|all|use)\s*\(\s*['"]([^'"]+)['"]`),
}

// Parse extracts routes from Express.js source code.
func (p *ExpressParser) Parse(filename string, content []byte) ParseResult {
	var result ParseResult
	lines := strings.Split(string(content), "\n")

	for i, line := range lines {
		lineNum := i + 1
		trimmed := strings.TrimSpace(line)

		// Skip comments
		if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") || strings.HasPrefix(trimmed, "*") {
			continue
		}

		for _, pat := range expressPatterns {
			matches := pat.FindAllStringSubmatch(line, -1)
			for _, m := range matches {
				method := strings.ToUpper(m[1])
				routePath := m[2]

				// "use" maps to ALL methods
				if method == "USE" {
					method = "ALL"
				}

				// Extract handler name if present
				handler := extractExpressHandler(line, m[0])

				result.Routes = append(result.Routes, Route{
					Method:    method,
					Pattern:   normalizePattern(routePath),
					Handler:   handler,
					File:      filename,
					Line:      lineNum,
					Framework: "express",
				})
			}
		}
	}

	return result
}

// handlerPattern matches a comma followed by an identifier (handler name).
var handlerPattern = regexp.MustCompile(`\s*,\s*([a-zA-Z_][\w.]*(?:\.\w+)*)`)

// extractExpressHandler tries to extract the handler function name.
func extractExpressHandler(line, matchPrefix string) string {
	// Find what comes after the route path in the argument list
	idx := strings.Index(line, matchPrefix)
	if idx < 0 {
		return ""
	}
	rest := line[idx+len(matchPrefix):]

	// Look for a comma followed by an identifier
	m := handlerPattern.FindStringSubmatch(rest)
	if len(m) > 1 {
		return m[1]
	}
	return ""
}

// expressParamPattern matches :param style parameters.
var expressParamPattern = regexp.MustCompile(`:([a-zA-Z_]\w*)`)

// normalizePattern converts Express-style params to a canonical form.
// :id -> {id}, :userId -> {userId}
func normalizePattern(pattern string) string {
	// Ensure leading slash
	if !strings.HasPrefix(pattern, "/") {
		pattern = "/" + pattern
	}

	// Remove trailing slash (except root)
	if len(pattern) > 1 && strings.HasSuffix(pattern, "/") {
		pattern = strings.TrimRight(pattern, "/")
	}
	if pattern == "" {
		pattern = "/"
	}

	// Convert :param to {param}
	pattern = expressParamPattern.ReplaceAllString(pattern, "{$1}")

	return pattern
}

// DetectExpress checks if the file content looks like Express.js code.
func DetectExpress(content []byte) bool {
	s := string(content)
	indicators := []string{
		"require('express')",
		`require("express")`,
		"from 'express'",
		`from "express"`,
		"express()",
		"express.Router()",
	}
	for _, ind := range indicators {
		if strings.Contains(s, ind) {
			return true
		}
	}
	return false
}

