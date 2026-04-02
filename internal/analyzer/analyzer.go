// Package analyzer detects route conflicts, shadows, and issues.
package analyzer

import (
	"fmt"
	"sort"
	"strings"

	"github.com/JSLEEKR/routecheck/internal/parser"
	"github.com/JSLEEKR/routecheck/internal/trie"
)

// Severity represents the severity of an issue.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
	SeverityInfo    Severity = "info"
)

// IssueType categorizes the type of route issue.
type IssueType string

const (
	IssueConflict       IssueType = "conflict"        // Two routes match the same request
	IssueShadowed       IssueType = "shadowed"         // A route is unreachable due to another
	IssueParamConflict  IssueType = "param_conflict"   // Different param names at same position
	IssueDuplicate      IssueType = "duplicate"        // Exact same method+pattern registered twice
	IssueMissingMethod  IssueType = "missing_method"   // Common patterns without expected methods
	IssueUnreachable    IssueType = "unreachable"      // Route shadowed by a catch-all
)

// Issue represents a detected route problem.
type Issue struct {
	Type     IssueType      `json:"type"`
	Severity Severity       `json:"severity"`
	Message  string         `json:"message"`
	Routes   []parser.Route `json:"routes"`
}

// Result holds the analysis output.
type Result struct {
	Issues     []Issue        `json:"issues"`
	TotalRoutes int           `json:"total_routes"`
	RoutesByMethod map[string]int `json:"routes_by_method"`
	RoutesByFramework map[string]int `json:"routes_by_framework"`
}

// Analyze inspects a collection of routes for conflicts and issues.
func Analyze(routes []parser.Route) Result {
	result := Result{
		RoutesByMethod:    make(map[string]int),
		RoutesByFramework: make(map[string]int),
	}

	result.TotalRoutes = len(routes)

	// Count routes by method and framework
	for _, r := range routes {
		result.RoutesByMethod[r.Method]++
		result.RoutesByFramework[r.Framework]++
	}

	// Build trie
	t := trie.New()
	t.InsertAll(routes)

	// Run all checks
	result.Issues = append(result.Issues, checkDuplicates(routes)...)
	result.Issues = append(result.Issues, checkConflicts(routes)...)
	result.Issues = append(result.Issues, checkParamConflicts(routes)...)
	result.Issues = append(result.Issues, checkShadowed(routes)...)
	result.Issues = append(result.Issues, checkMissingMethods(routes)...)

	// Sort issues by severity (error first, then warning, then info)
	sort.Slice(result.Issues, func(i, j int) bool {
		return severityOrder(result.Issues[i].Severity) < severityOrder(result.Issues[j].Severity)
	})

	return result
}

func severityOrder(s Severity) int {
	switch s {
	case SeverityError:
		return 0
	case SeverityWarning:
		return 1
	case SeverityInfo:
		return 2
	default:
		return 3
	}
}

// checkDuplicates finds exact duplicate routes (same method + same pattern).
func checkDuplicates(routes []parser.Route) []Issue {
	var issues []Issue
	type key struct {
		Method  string
		Pattern string
	}
	seen := make(map[key][]parser.Route)

	for _, r := range routes {
		k := key{Method: r.Method, Pattern: r.Pattern}
		seen[k] = append(seen[k], r)
	}

	for k, rs := range seen {
		if len(rs) > 1 {
			issues = append(issues, Issue{
				Type:     IssueDuplicate,
				Severity: SeverityError,
				Message:  fmt.Sprintf("Duplicate route: %s %s registered %d times", k.Method, k.Pattern, len(rs)),
				Routes:   rs,
			})
		}
	}

	return issues
}

// checkConflicts finds routes that could match the same request.
// e.g., GET /users/{id} and GET /users/{userId} with different param names
// e.g., GET /users/{id} and GET /users/admin (static vs param)
func checkConflicts(routes []parser.Route) []Issue {
	var issues []Issue

	// Group routes by method
	byMethod := groupByMethod(routes)

	for method, methodRoutes := range byMethod {
		for i := 0; i < len(methodRoutes); i++ {
			for j := i + 1; j < len(methodRoutes); j++ {
				r1 := methodRoutes[i]
				r2 := methodRoutes[j]

				if r1.Pattern == r2.Pattern {
					continue // already caught by duplicate check
				}

				if routesConflict(r1.Pattern, r2.Pattern) {
					issues = append(issues, Issue{
						Type:     IssueConflict,
						Severity: SeverityWarning,
						Message:  fmt.Sprintf("Potential conflict: %s %s vs %s %s", method, r1.Pattern, method, r2.Pattern),
						Routes:   []parser.Route{r1, r2},
					})
				}
			}
		}
	}

	return issues
}

// routesConflict checks if two route patterns could match the same URL.
func routesConflict(p1, p2 string) bool {
	segs1 := trie.PathSegments(p1)
	segs2 := trie.PathSegments(p2)

	if len(segs1) != len(segs2) {
		return false
	}

	for i := range segs1 {
		s1Param := isParam(segs1[i])
		s2Param := isParam(segs2[i])

		// If both are static and different, no conflict
		if !s1Param && !s2Param && segs1[i] != segs2[i] {
			return false
		}
	}

	return true
}

// checkParamConflicts finds routes with different parameter names at the same position.
// e.g., GET /users/{id}/posts vs GET /users/{userId}/comments
func checkParamConflicts(routes []parser.Route) []Issue {
	var issues []Issue
	byMethod := groupByMethod(routes)

	for _, methodRoutes := range byMethod {
		for i := 0; i < len(methodRoutes); i++ {
			for j := i + 1; j < len(methodRoutes); j++ {
				r1 := methodRoutes[i]
				r2 := methodRoutes[j]

				segs1 := trie.PathSegments(r1.Pattern)
				segs2 := trie.PathSegments(r2.Pattern)

				minLen := len(segs1)
				if len(segs2) < minLen {
					minLen = len(segs2)
				}

				for k := 0; k < minLen; k++ {
					if isParam(segs1[k]) && isParam(segs2[k]) {
						name1 := paramName(segs1[k])
						name2 := paramName(segs2[k])
						if name1 != name2 {
							// Only flag if the rest of the path is structurally similar
							if routesConflict(r1.Pattern, r2.Pattern) {
								issues = append(issues, Issue{
									Type:     IssueParamConflict,
									Severity: SeverityWarning,
									Message:  fmt.Sprintf("Parameter name conflict at position %d: {%s} vs {%s}", k, name1, name2),
									Routes:   []parser.Route{r1, r2},
								})
							}
						}
					}
				}
			}
		}
	}

	return issues
}

// checkShadowed finds routes that are unreachable because an earlier route
// with a parameter or catch-all would match first.
func checkShadowed(routes []parser.Route) []Issue {
	var issues []Issue
	byMethod := groupByMethod(routes)

	for method, methodRoutes := range byMethod {
		// Sort by line number (registration order matters)
		sort.Slice(methodRoutes, func(i, j int) bool {
			if methodRoutes[i].File == methodRoutes[j].File {
				return methodRoutes[i].Line < methodRoutes[j].Line
			}
			return methodRoutes[i].File < methodRoutes[j].File
		})

		for i := 0; i < len(methodRoutes); i++ {
			for j := i + 1; j < len(methodRoutes); j++ {
				earlier := methodRoutes[i]
				later := methodRoutes[j]

				if shadows(earlier.Pattern, later.Pattern) {
					issues = append(issues, Issue{
						Type:     IssueShadowed,
						Severity: SeverityError,
						Message:  fmt.Sprintf("Route %s %s (line %d) is shadowed by %s %s (line %d)", method, later.Pattern, later.Line, method, earlier.Pattern, earlier.Line),
						Routes:   []parser.Route{earlier, later},
					})
				}
			}
		}
	}

	return issues
}

// shadows returns true if the earlier route would always match requests
// intended for the later route.
func shadows(earlier, later string) bool {
	segsE := trie.PathSegments(earlier)
	segsL := trie.PathSegments(later)

	if len(segsE) != len(segsL) {
		return false
	}

	hasShadow := false
	for i := range segsE {
		eParam := isParam(segsE[i])
		lParam := isParam(segsL[i])

		if !eParam && !lParam {
			if segsE[i] != segsL[i] {
				return false
			}
		} else if eParam && !lParam {
			// Earlier has param, later has static — earlier shadows later
			hasShadow = true
		} else if !eParam && lParam {
			// Earlier has static, later has param — no shadow
			return false
		}
		// both params — neutral
	}

	return hasShadow
}

// checkMissingMethods finds REST resources that are missing common HTTP methods.
// If a path has GET and POST but no PUT/DELETE, it might be intentional but worth noting.
func checkMissingMethods(routes []parser.Route) []Issue {
	var issues []Issue

	// Group routes by normalized base pattern
	type patternMethods struct {
		Methods map[string]bool
		Routes  []parser.Route
	}
	patterns := make(map[string]*patternMethods)

	for _, r := range routes {
		if r.Method == "ALL" {
			continue
		}
		if _, ok := patterns[r.Pattern]; !ok {
			patterns[r.Pattern] = &patternMethods{
				Methods: make(map[string]bool),
			}
		}
		patterns[r.Pattern].Methods[r.Method] = true
		patterns[r.Pattern].Routes = append(patterns[r.Pattern].Routes, r)
	}

	// Only flag patterns that have at least 2 methods but are missing common ones
	commonCRUD := []string{"GET", "POST", "PUT", "DELETE"}
	for pattern, pm := range patterns {
		if len(pm.Methods) < 2 {
			continue
		}

		var missing []string
		for _, m := range commonCRUD {
			if !pm.Methods[m] {
				missing = append(missing, m)
			}
		}

		// Only flag if they have 3+ methods but missing 1
		if len(pm.Methods) >= 3 && len(missing) == 1 {
			issues = append(issues, Issue{
				Type:     IssueMissingMethod,
				Severity: SeverityInfo,
				Message:  fmt.Sprintf("Pattern %s has %d methods but missing %s — intentional?", pattern, len(pm.Methods), strings.Join(missing, ", ")),
				Routes:   pm.Routes,
			})
		}
	}

	return issues
}

// groupByMethod groups routes by their HTTP method.
// Routes with "ALL" are added to every method group they might conflict with.
func groupByMethod(routes []parser.Route) map[string][]parser.Route {
	result := make(map[string][]parser.Route)
	var allRoutes []parser.Route

	for _, r := range routes {
		if r.Method == "ALL" {
			allRoutes = append(allRoutes, r)
		} else {
			result[r.Method] = append(result[r.Method], r)
		}
	}

	// Add ALL routes to each specific method group
	if len(allRoutes) > 0 {
		methods := []string{"GET", "POST", "PUT", "DELETE", "PATCH", "HEAD", "OPTIONS"}
		for _, m := range methods {
			result[m] = append(result[m], allRoutes...)
		}
	}

	return result
}

// HasErrors returns true if there are any error-severity issues.
func (r *Result) HasErrors() bool {
	for _, issue := range r.Issues {
		if issue.Severity == SeverityError {
			return true
		}
	}
	return false
}

// HasIssues returns true if there are any issues at all.
func (r *Result) HasIssues() bool {
	return len(r.Issues) > 0
}

// ErrorCount returns the count of error-severity issues.
func (r *Result) ErrorCount() int {
	count := 0
	for _, issue := range r.Issues {
		if issue.Severity == SeverityError {
			count++
		}
	}
	return count
}

// WarningCount returns the count of warning-severity issues.
func (r *Result) WarningCount() int {
	count := 0
	for _, issue := range r.Issues {
		if issue.Severity == SeverityWarning {
			count++
		}
	}
	return count
}

func isParam(segment string) bool {
	return strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}")
}

func paramName(segment string) string {
	if isParam(segment) {
		return segment[1 : len(segment)-1]
	}
	return ""
}
