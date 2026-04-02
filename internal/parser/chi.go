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

	// Track nested Route() groups by analyzing braces
	var prefixStack []string
	braceCount := 0
	braceAtPrefix := map[int]bool{} // brace depth when a Route() was opened

	for i, line := range lines {
		lineNum := i + 1
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "//") {
			continue
		}

		// Check for Route() group openings
		gm := chiGroupPattern.FindStringSubmatch(line)
		if gm != nil && gm[2] == "Route" {
			prefixStack = append(prefixStack, gm[3])
			braceAtPrefix[braceCount+strings.Count(line, "{")] = true
		}

		// Count braces for tracking group nesting
		openBraces := strings.Count(line, "{")
		closeBraces := strings.Count(line, "}")
		braceCount += openBraces - closeBraces

		// Pop prefix stack on group close
		if closeBraces > 0 && len(prefixStack) > 0 {
			// Simplified: pop when brace count drops
			if braceCount < len(prefixStack) {
				prefixStack = prefixStack[:braceCount]
			}
		}

		currentPrefix := strings.Join(prefixStack, "")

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

// normalizeChiPattern converts Chi path params to canonical form.
// {id} stays as {id}, {id:[0-9]+} -> {id}
func normalizeChiPattern(pattern string) string {
	if !strings.HasPrefix(pattern, "/") {
		pattern = "/" + pattern
	}

	if len(pattern) > 1 && strings.HasSuffix(pattern, "/") {
		pattern = strings.TrimRight(pattern, "/")
	}

	// Remove regex constraints: {id:[0-9]+} -> {id}
	re := regexp.MustCompile(`\{(\w+):[^}]+\}`)
	pattern = re.ReplaceAllString(pattern, "{$1}")

	return pattern
}

// extractChiHandler extracts handler name from Chi route definition.
func extractChiHandler(line, matchPrefix string) string {
	idx := strings.Index(line, matchPrefix)
	if idx < 0 {
		return ""
	}
	rest := line[idx+len(matchPrefix):]
	re := regexp.MustCompile(`\s*,\s*([a-zA-Z_][\w.]*(?:\.\w+)*)`)
	m := re.FindStringSubmatch(rest)
	if len(m) > 1 {
		return m[1]
	}
	return ""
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
