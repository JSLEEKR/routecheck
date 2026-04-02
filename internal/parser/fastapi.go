package parser

import (
	"regexp"
	"strings"
)

// FastAPIParser extracts route definitions from FastAPI (Python) source files.
type FastAPIParser struct{}

// Name returns "fastapi".
func (p *FastAPIParser) Name() string { return "fastapi" }

// fastapiPatterns matches FastAPI route definitions like:
//
//	@app.get("/users")
//	@router.post("/items/{item_id}")
//	@app.api_route("/multi", methods=["GET", "POST"])
var fastapiPatterns = []*regexp.Regexp{
	// @app.method("/path") or @router.method("/path")
	regexp.MustCompile(`@\s*(\w+)\s*\.\s*(get|post|put|delete|patch|head|options)\s*\(\s*["']([^"']+)["']`),
	// @app.api_route("/path", methods=[...])
	regexp.MustCompile(`@\s*(\w+)\s*\.\s*api_route\s*\(\s*["']([^"']+)["']`),
}

// fastapiIncludePattern matches router inclusion:
//
//	app.include_router(router, prefix="/api/v1")
var fastapiIncludePattern = regexp.MustCompile(`(\w+)\.include_router\s*\(\s*(\w+)\s*(?:,\s*prefix\s*=\s*["']([^"']+)["'])?`)

// fastapiRouterPattern matches APIRouter creation:
//
//	router = APIRouter(prefix="/items")
var fastapiRouterPattern = regexp.MustCompile(`(\w+)\s*=\s*APIRouter\s*\(\s*(?:prefix\s*=\s*["']([^"']+)["'])?`)

// Parse extracts routes from FastAPI source code.
func (p *FastAPIParser) Parse(filename string, content []byte) ParseResult {
	var result ParseResult
	lines := strings.Split(string(content), "\n")

	// First pass: detect router prefixes
	routerPrefixes := make(map[string]string)
	for _, line := range lines {
		// APIRouter(prefix="/...")
		m := fastapiRouterPattern.FindStringSubmatch(line)
		if m != nil {
			varName := m[1]
			prefix := m[2]
			routerPrefixes[varName] = prefix
		}

		// include_router(router, prefix="/...")
		m = fastapiIncludePattern.FindStringSubmatch(line)
		if m != nil {
			routerVar := m[2]
			includePrefix := m[3]
			if existing, ok := routerPrefixes[routerVar]; ok {
				routerPrefixes[routerVar] = includePrefix + existing
			} else {
				routerPrefixes[routerVar] = includePrefix
			}
		}
	}

	// Second pass: extract decorated routes
	for i, line := range lines {
		lineNum := i + 1
		trimmed := strings.TrimSpace(line)

		// Skip comments
		if strings.HasPrefix(trimmed, "#") {
			continue
		}

		// Standard decorators: @app.get("/path")
		m := fastapiPatterns[0].FindStringSubmatch(line)
		if m != nil {
			receiver := m[1]
			method := strings.ToUpper(m[2])
			routePath := m[3]

			// Apply router prefix
			if prefix, ok := routerPrefixes[receiver]; ok {
				routePath = prefix + routePath
			}

			// Extract handler from next line
			handler := ""
			if i+1 < len(lines) {
				handler = extractFastAPIHandler(lines[i+1])
			}

			result.Routes = append(result.Routes, Route{
				Method:    method,
				Pattern:   normalizeFastAPIPattern(routePath),
				Handler:   handler,
				File:      filename,
				Line:      lineNum,
				Framework: "fastapi",
			})
			continue
		}

		// api_route decorator
		m = fastapiPatterns[1].FindStringSubmatch(line)
		if m != nil {
			receiver := m[1]
			routePath := m[2]

			if prefix, ok := routerPrefixes[receiver]; ok {
				routePath = prefix + routePath
			}

			// Extract methods from the decorator
			methods := extractFastAPIMethods(line)
			if len(methods) == 0 {
				methods = []string{"ALL"}
			}

			handler := ""
			if i+1 < len(lines) {
				handler = extractFastAPIHandler(lines[i+1])
			}

			for _, method := range methods {
				result.Routes = append(result.Routes, Route{
					Method:    method,
					Pattern:   normalizeFastAPIPattern(routePath),
					Handler:   handler,
					File:      filename,
					Line:      lineNum,
					Framework: "fastapi",
				})
			}
		}
	}

	return result
}

// Pre-compiled patterns for FastAPI normalization and extraction.
var (
	fastapiTypePattern    = regexp.MustCompile(`\{(\w+):[^}]+\}`)
	fastapiHandlerPattern = regexp.MustCompile(`(?:async\s+)?def\s+(\w+)`)
	fastapiMethodsPattern = regexp.MustCompile(`methods\s*=\s*\[([^\]]+)\]`)
)

// normalizeFastAPIPattern converts FastAPI path params to canonical form.
// {item_id} stays as {item_id}, {item_id:int} -> {item_id}
func normalizeFastAPIPattern(pattern string) string {
	if !strings.HasPrefix(pattern, "/") {
		pattern = "/" + pattern
	}

	if len(pattern) > 1 && strings.HasSuffix(pattern, "/") {
		pattern = strings.TrimRight(pattern, "/")
	}
	if pattern == "" {
		pattern = "/"
	}

	// Remove type annotations: {id:int} -> {id}
	pattern = fastapiTypePattern.ReplaceAllString(pattern, "{$1}")

	return pattern
}

// extractFastAPIHandler extracts the function name from def/async def lines.
func extractFastAPIHandler(line string) string {
	m := fastapiHandlerPattern.FindStringSubmatch(line)
	if len(m) > 1 {
		return m[1]
	}
	return ""
}

// extractFastAPIMethods extracts methods from api_route decorator.
func extractFastAPIMethods(line string) []string {
	m := fastapiMethodsPattern.FindStringSubmatch(line)
	if len(m) < 2 {
		return nil
	}

	var methods []string
	parts := strings.Split(m[1], ",")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		p = strings.Trim(p, `"'`)
		if p != "" {
			methods = append(methods, strings.ToUpper(p))
		}
	}
	return methods
}

// DetectFastAPI checks if the file looks like FastAPI code.
func DetectFastAPI(content []byte) bool {
	s := string(content)
	indicators := []string{
		"from fastapi",
		"import FastAPI",
		"import APIRouter",
		"FastAPI()",
		"APIRouter(",
	}
	for _, ind := range indicators {
		if strings.Contains(s, ind) {
			return true
		}
	}
	return false
}
