package parser

import (
	"regexp"
	"strings"
)

// ChiParser extracts route definitions from Chi (Go) source files.
type ChiParser struct{}

// Name returns "chi".
func (p *ChiParser) Name() string { return "chi" }

// chiPatterns matches Chi route definitions like:
//
//	r.Get("/users", listUsers)
//	r.Post("/items/{id}", createItem)
//	r.Method("CUSTOM", "/path", handler)
var chiPatterns = []*regexp.Regexp{
	// r.Get("/path", handler)
	regexp.MustCompile(`(\w+)\s*\.\s*(Get|Post|Put|Delete|Patch|Head|Options|Connect|Trace)\s*\(\s*"([^"]+)"`),
	// r.Method("METHOD", "/path", handler)
	regexp.MustCompile(`(\w+)\s*\.\s*Method\s*\(\s*"([^"]+)"\s*,\s*"([^"]+)"`),
	// r.Handle("/path", handler)
	regexp.MustCompile(`(\w+)\s*\.\s*Handle\s*\(\s*"([^"]+)"`),
}

// chiGroupPattern matches route group/mount definitions:
//
//	r.Route("/api", func(r chi.Router) { ... })
//	r.Mount("/admin", adminRouter)
var chiGroupPattern = regexp.MustCompile(`(\w+)\s*\.\s*(Route|Mount)\s*\(\s*"([^"]+)"`)

// Parse extracts routes from Chi source code.
func (p *ChiParser) Parse(filename string, content []byte) ParseResult {
	var result ParseResult
	lines := strings.Split(string(content), "\n")

	// Track nested Route() groups by analyzing braces.
	// Each entry records the prefix and the brace depth at the point of opening.
	type groupEntry struct {
		prefix   string
		braceAt  int // brace depth BEFORE processing the Route() line
	}
	var groupStack []groupEntry
	braceDepth := 0

	for i, line := range lines {
		lineNum := i + 1
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "//") {
			continue
		}

		// Snapshot brace depth before processing this line
		prevDepth := braceDepth

		// Check for Route() group openings — must happen before brace counting
		// so we record the depth *before* the opening brace on this line.
		gm := chiGroupPattern.FindStringSubmatch(line)
		isRouteGroup := gm != nil && gm[2] == "Route"

		// Count braces for tracking group nesting.
		// Only count braces outside of string literals and route pattern params.
		// Use a simplified approach: count structural braces.
		openBraces := countStructuralBraces(line, '{')
		closeBraces := countStructuralBraces(line, '}')
		braceDepth += openBraces - closeBraces

		if isRouteGroup {
			groupStack = append(groupStack, groupEntry{
				prefix:  gm[3],
				braceAt: prevDepth,
			})
		}

		// Pop group stack: if brace depth has dropped to or below the depth
		// at which a group was opened, the group's closure is complete.
		for len(groupStack) > 0 && braceDepth <= groupStack[len(groupStack)-1].braceAt {
			groupStack = groupStack[:len(groupStack)-1]
		}

		currentPrefix := ""
		for _, g := range groupStack {
			currentPrefix += g.prefix
		}

		// Match standard method routes: r.Get("/path", handler)
		m := chiPatterns[0].FindAllStringSubmatch(line, -1)
		for _, match := range m {
			method := strings.ToUpper(match[2])
			routePath := match[3]

			handler := extractChiHandler(line, match[0])

			result.Routes = append(result.Routes, Route{
				Method:    method,
				Pattern:   normalizeChiPattern(currentPrefix + routePath),
				Handler:   handler,
				File:      filename,
				Line:      lineNum,
				Framework: "chi",
			})
		}

		// Match Method() calls: r.Method("GET", "/path", handler)
		m2 := chiPatterns[1].FindAllStringSubmatch(line, -1)
		for _, match := range m2 {
			method := strings.ToUpper(match[2])
			routePath := match[3]

			result.Routes = append(result.Routes, Route{
				Method:    method,
				Pattern:   normalizeChiPattern(currentPrefix + routePath),
				File:      filename,
				Line:      lineNum,
				Framework: "chi",
			})
		}

		// Match Handle() calls: r.Handle("/path", handler)
		m3 := chiPatterns[2].FindAllStringSubmatch(line, -1)
		for _, match := range m3 {
			routePath := match[2]

			result.Routes = append(result.Routes, Route{
				Method:    "ALL",
				Pattern:   normalizeChiPattern(currentPrefix + routePath),
				File:      filename,
				Line:      lineNum,
				Framework: "chi",
			})
		}
	}

	return result
}

// Pre-compiled patterns for Chi normalization and handler extraction.
var (
	chiConstraintPattern = regexp.MustCompile(`\{(\w+):[^}]+\}`)
	chiHandlerPattern    = regexp.MustCompile(`\s*,\s*([a-zA-Z_][\w.]*(?:\.\w+)*)`)
)

// normalizeChiPattern converts Chi path params to canonical form.
// {id} stays as {id}, {id:[0-9]+} -> {id}
func normalizeChiPattern(pattern string) string {
	if !strings.HasPrefix(pattern, "/") {
		pattern = "/" + pattern
	}

	if len(pattern) > 1 && strings.HasSuffix(pattern, "/") {
		pattern = strings.TrimRight(pattern, "/")
	}
	if pattern == "" {
		pattern = "/"
	}

	// Remove regex constraints: {id:[0-9]+} -> {id}
	pattern = chiConstraintPattern.ReplaceAllString(pattern, "{$1}")

	return pattern
}

// extractChiHandler extracts handler name from Chi route definition.
func extractChiHandler(line, matchPrefix string) string {
	idx := strings.Index(line, matchPrefix)
	if idx < 0 {
		return ""
	}
	rest := line[idx+len(matchPrefix):]
	m := chiHandlerPattern.FindStringSubmatch(rest)
	if len(m) > 1 {
		return m[1]
	}
	return ""
}

// countStructuralBraces counts braces that are structural Go code (not inside
// string literals or backtick strings). This prevents route params like
// {id:[0-9]+} inside strings from corrupting the brace depth count.
func countStructuralBraces(line string, target byte) int {
	count := 0
	inDouble := false
	inBack := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		switch {
		case ch == '\\' && inDouble:
			i++ // skip escaped character
		case ch == '"' && !inBack:
			inDouble = !inDouble
		case ch == '`' && !inDouble:
			inBack = !inBack
		case ch == target && !inDouble && !inBack:
			count++
		}
	}
	return count
}

// DetectChi checks if the file content looks like Chi framework code.
func DetectChi(content []byte) bool {
	s := string(content)
	indicators := []string{
		`"github.com/go-chi/chi"`,
		`"github.com/go-chi/chi/v5"`,
		"chi.NewRouter()",
		"chi.Router",
	}
	for _, ind := range indicators {
		if strings.Contains(s, ind) {
			return true
		}
	}
	return false
}
