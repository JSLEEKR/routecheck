package analyzer

import (
	"testing"

	"github.com/JSLEEKR/routecheck/internal/parser"
)

func TestAnalyze_NoRoutes(t *testing.T) {
	result := Analyze(nil)
	if result.TotalRoutes != 0 {
		t.Errorf("expected 0 total routes, got %d", result.TotalRoutes)
	}
	if len(result.Issues) != 0 {
		t.Errorf("expected 0 issues, got %d", len(result.Issues))
	}
}

func TestAnalyze_CleanRoutes(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/users", File: "a.go", Line: 1, Framework: "gin"},
		{Method: "POST", Pattern: "/users", File: "a.go", Line: 2, Framework: "gin"},
		{Method: "GET", Pattern: "/users/{id}", File: "a.go", Line: 3, Framework: "gin"},
		{Method: "PUT", Pattern: "/users/{id}", File: "a.go", Line: 4, Framework: "gin"},
		{Method: "DELETE", Pattern: "/users/{id}", File: "a.go", Line: 5, Framework: "gin"},
		{Method: "POST", Pattern: "/users/{id}", File: "a.go", Line: 6, Framework: "gin"},
	}

	result := Analyze(routes)
	if result.TotalRoutes != 6 {
		t.Errorf("expected 6 total routes, got %d", result.TotalRoutes)
	}
	// Only info-level issues are acceptable (missing_method for /users with 2 methods won't trigger)
	for _, issue := range result.Issues {
		if issue.Severity == SeverityError || issue.Severity == SeverityWarning {
			t.Errorf("unexpected %s issue: %s", issue.Severity, issue.Message)
		}
	}
}

func TestAnalyze_Duplicate(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/users", File: "a.go", Line: 1},
		{Method: "GET", Pattern: "/users", File: "a.go", Line: 5},
	}

	result := Analyze(routes)
	found := false
	for _, issue := range result.Issues {
		if issue.Type == IssueDuplicate {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected duplicate issue")
	}
}

func TestAnalyze_Conflict_StaticVsParam(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/users/{id}", File: "a.go", Line: 1},
		{Method: "GET", Pattern: "/users/admin", File: "a.go", Line: 2},
	}

	result := Analyze(routes)
	found := false
	for _, issue := range result.Issues {
		if issue.Type == IssueConflict || issue.Type == IssueShadowed {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected conflict or shadow issue for static vs param")
	}
}

func TestAnalyze_ParamConflict(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/users/{id}", File: "a.go", Line: 1},
		{Method: "GET", Pattern: "/users/{userId}", File: "a.go", Line: 2},
	}

	result := Analyze(routes)
	found := false
	for _, issue := range result.Issues {
		if issue.Type == IssueParamConflict {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected param conflict issue")
	}
}

func TestAnalyze_Shadowed(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/users/{id}", File: "a.go", Line: 1},
		{Method: "GET", Pattern: "/users/admin", File: "a.go", Line: 5},
	}

	result := Analyze(routes)
	found := false
	for _, issue := range result.Issues {
		if issue.Type == IssueShadowed {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected shadowed issue")
	}
}

func TestAnalyze_RoutesByMethod(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/a", Framework: "gin"},
		{Method: "GET", Pattern: "/b", Framework: "gin"},
		{Method: "POST", Pattern: "/a", Framework: "express"},
	}

	result := Analyze(routes)
	if result.RoutesByMethod["GET"] != 2 {
		t.Errorf("expected 2 GET routes, got %d", result.RoutesByMethod["GET"])
	}
	if result.RoutesByMethod["POST"] != 1 {
		t.Errorf("expected 1 POST route, got %d", result.RoutesByMethod["POST"])
	}
}

func TestAnalyze_RoutesByFramework(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/a", Framework: "gin"},
		{Method: "GET", Pattern: "/b", Framework: "gin"},
		{Method: "POST", Pattern: "/a", Framework: "express"},
	}

	result := Analyze(routes)
	if result.RoutesByFramework["gin"] != 2 {
		t.Errorf("expected 2 gin routes, got %d", result.RoutesByFramework["gin"])
	}
	if result.RoutesByFramework["express"] != 1 {
		t.Errorf("expected 1 express route, got %d", result.RoutesByFramework["express"])
	}
}

func TestResult_HasErrors(t *testing.T) {
	r := &Result{
		Issues: []Issue{
			{Severity: SeverityWarning},
		},
	}
	if r.HasErrors() {
		t.Error("should not have errors")
	}

	r.Issues = append(r.Issues, Issue{Severity: SeverityError})
	if !r.HasErrors() {
		t.Error("should have errors")
	}
}

func TestResult_HasIssues(t *testing.T) {
	r := &Result{}
	if r.HasIssues() {
		t.Error("should not have issues")
	}

	r.Issues = append(r.Issues, Issue{Severity: SeverityInfo})
	if !r.HasIssues() {
		t.Error("should have issues")
	}
}

func TestResult_ErrorCount(t *testing.T) {
	r := &Result{
		Issues: []Issue{
			{Severity: SeverityError},
			{Severity: SeverityWarning},
			{Severity: SeverityError},
			{Severity: SeverityInfo},
		},
	}
	if r.ErrorCount() != 2 {
		t.Errorf("expected 2 errors, got %d", r.ErrorCount())
	}
}

func TestResult_WarningCount(t *testing.T) {
	r := &Result{
		Issues: []Issue{
			{Severity: SeverityError},
			{Severity: SeverityWarning},
			{Severity: SeverityWarning},
			{Severity: SeverityInfo},
		},
	}
	if r.WarningCount() != 2 {
		t.Errorf("expected 2 warnings, got %d", r.WarningCount())
	}
}

func TestCheckDuplicates_NoDuplicates(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/a"},
		{Method: "POST", Pattern: "/a"},
	}
	issues := checkDuplicates(routes)
	if len(issues) != 0 {
		t.Errorf("expected 0 issues, got %d", len(issues))
	}
}

func TestCheckDuplicates_Found(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/a", File: "a.go", Line: 1},
		{Method: "GET", Pattern: "/a", File: "a.go", Line: 5},
	}
	issues := checkDuplicates(routes)
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(issues))
	}
	if issues[0].Type != IssueDuplicate {
		t.Errorf("type = %q, want duplicate", issues[0].Type)
	}
	if issues[0].Severity != SeverityError {
		t.Errorf("severity = %q, want error", issues[0].Severity)
	}
}

func TestCheckDuplicates_TripleDuplicate(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/a", File: "a.go", Line: 1},
		{Method: "GET", Pattern: "/a", File: "b.go", Line: 1},
		{Method: "GET", Pattern: "/a", File: "c.go", Line: 1},
	}
	issues := checkDuplicates(routes)
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(issues))
	}
	if len(issues[0].Routes) != 3 {
		t.Errorf("expected 3 routes in issue, got %d", len(issues[0].Routes))
	}
}

func TestRoutesConflict(t *testing.T) {
	tests := []struct {
		p1, p2 string
		want   bool
	}{
		{"/users/{id}", "/users/admin", true},
		{"/users/{id}", "/users/{userId}", true},
		{"/users/{id}", "/products/{id}", false},
		{"/users", "/users", true},
		{"/users/{id}/posts", "/users/{id}/comments", false},
		{"/a/b/c", "/a/b/d", false},
		{"/a/{x}/c", "/a/{y}/c", true},
		{"/users", "/users/{id}", false}, // different length
	}

	for _, tt := range tests {
		t.Run(tt.p1+"_vs_"+tt.p2, func(t *testing.T) {
			if got := routesConflict(tt.p1, tt.p2); got != tt.want {
				t.Errorf("routesConflict(%q, %q) = %v, want %v", tt.p1, tt.p2, got, tt.want)
			}
		})
	}
}

func TestShadows(t *testing.T) {
	tests := []struct {
		earlier, later string
		want           bool
	}{
		{"/users/{id}", "/users/admin", true},    // param shadows static
		{"/users/admin", "/users/{id}", false},    // static does not shadow param
		{"/users/{id}", "/users/{userId}", false}, // both params, no shadow
		{"/users", "/users", false},               // same static, no shadow
		{"/a/{x}/c", "/a/b/c", true},              // param shadows static in middle
	}

	for _, tt := range tests {
		t.Run(tt.earlier+"_shadows_"+tt.later, func(t *testing.T) {
			if got := shadows(tt.earlier, tt.later); got != tt.want {
				t.Errorf("shadows(%q, %q) = %v, want %v", tt.earlier, tt.later, got, tt.want)
			}
		})
	}
}

func TestCheckConflicts_NoConflict(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/users"},
		{Method: "GET", Pattern: "/products"},
	}
	issues := checkConflicts(routes)
	if len(issues) != 0 {
		t.Errorf("expected 0 issues, got %d", len(issues))
	}
}

func TestCheckConflicts_DifferentMethods(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/users/{id}"},
		{Method: "POST", Pattern: "/users/admin"},
	}
	issues := checkConflicts(routes)
	if len(issues) != 0 {
		t.Errorf("expected 0 issues (different methods), got %d", len(issues))
	}
}

func TestCheckConflicts_ALLMethod(t *testing.T) {
	routes := []parser.Route{
		{Method: "ALL", Pattern: "/users/{id}", File: "a.go", Line: 1},
		{Method: "GET", Pattern: "/users/admin", File: "a.go", Line: 2},
	}
	issues := checkConflicts(routes)
	if len(issues) == 0 {
		t.Error("expected conflict issue for ALL method vs specific method")
	}
}

func TestCheckParamConflicts(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/users/{id}", File: "a.go", Line: 1},
		{Method: "GET", Pattern: "/users/{userId}", File: "a.go", Line: 2},
	}
	issues := checkParamConflicts(routes)
	if len(issues) == 0 {
		t.Error("expected param conflict issue")
	}
}

func TestCheckParamConflicts_SameName(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/users/{id}/posts"},
		{Method: "GET", Pattern: "/users/{id}/comments"},
	}
	issues := checkParamConflicts(routes)
	if len(issues) != 0 {
		t.Errorf("expected 0 issues (same param name), got %d", len(issues))
	}
}

func TestCheckMissingMethods_Complete(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/users"},
		{Method: "POST", Pattern: "/users"},
		{Method: "PUT", Pattern: "/users"},
		{Method: "DELETE", Pattern: "/users"},
	}
	issues := checkMissingMethods(routes)
	if len(issues) != 0 {
		t.Errorf("expected 0 issues (all CRUD), got %d", len(issues))
	}
}

func TestCheckMissingMethods_MissingOne(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/users"},
		{Method: "POST", Pattern: "/users"},
		{Method: "PUT", Pattern: "/users"},
		// Missing DELETE
	}
	issues := checkMissingMethods(routes)
	if len(issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(issues))
	}
	if issues[0].Type != IssueMissingMethod {
		t.Errorf("type = %q, want missing_method", issues[0].Type)
	}
}

func TestCheckMissingMethods_SingleMethod(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/health"},
	}
	issues := checkMissingMethods(routes)
	if len(issues) != 0 {
		t.Errorf("expected 0 issues (single method), got %d", len(issues))
	}
}

func TestAnalyze_IssuesSortedBySeverity(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/users/{id}", File: "a.go", Line: 1},
		{Method: "GET", Pattern: "/users/admin", File: "a.go", Line: 2},
		{Method: "GET", Pattern: "/users/{id}", File: "a.go", Line: 3}, // duplicate
	}

	result := Analyze(routes)
	if len(result.Issues) == 0 {
		t.Fatal("expected issues")
	}

	// Errors should come first
	lastSeverity := SeverityError
	for _, issue := range result.Issues {
		if severityOrder(issue.Severity) < severityOrder(lastSeverity) {
			t.Error("issues not sorted by severity")
		}
		lastSeverity = issue.Severity
	}
}

func TestIsParam(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"{id}", true},
		{"{userId}", true},
		{"users", false},
		{"{}", true},
		{"id", false},
	}
	for _, tt := range tests {
		if got := isParam(tt.input); got != tt.want {
			t.Errorf("isParam(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestParamName(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"{id}", "id"},
		{"{userId}", "userId"},
		{"users", ""},
	}
	for _, tt := range tests {
		if got := paramName(tt.input); got != tt.want {
			t.Errorf("paramName(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestGroupByMethod(t *testing.T) {
	routes := []parser.Route{
		{Method: "GET", Pattern: "/a"},
		{Method: "POST", Pattern: "/b"},
		{Method: "ALL", Pattern: "/c"},
	}

	groups := groupByMethod(routes)

	// ALL should be in every group
	if len(groups["GET"]) != 2 { // /a + /c
		t.Errorf("expected 2 GET routes, got %d", len(groups["GET"]))
	}
	if len(groups["POST"]) != 2 { // /b + /c
		t.Errorf("expected 2 POST routes, got %d", len(groups["POST"]))
	}
	if len(groups["DELETE"]) != 1 { // /c only
		t.Errorf("expected 1 DELETE route, got %d", len(groups["DELETE"]))
	}
}
