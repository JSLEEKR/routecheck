package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/JSLEEKR/routecheck/internal/analyzer"
	"github.com/JSLEEKR/routecheck/internal/parser"
)

func TestWriteText_NoIssues(t *testing.T) {
	var buf bytes.Buffer
	result := analyzer.Result{
		TotalRoutes: 5,
	}

	err := Write(&buf, result, FormatText, "1.0.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "5 routes") {
		t.Errorf("output should mention 5 routes: %s", output)
	}
	if !strings.Contains(output, "No issues found") {
		t.Errorf("output should say no issues: %s", output)
	}
}

func TestWriteText_WithErrors(t *testing.T) {
	var buf bytes.Buffer
	result := analyzer.Result{
		TotalRoutes: 3,
		Issues: []analyzer.Issue{
			{
				Type:     analyzer.IssueDuplicate,
				Severity: analyzer.SeverityError,
				Message:  "Duplicate route: GET /users",
				Routes: []parser.Route{
					{Method: "GET", Pattern: "/users", File: "a.go", Line: 1},
					{Method: "GET", Pattern: "/users", File: "a.go", Line: 5},
				},
			},
		},
		RoutesByMethod:    map[string]int{"GET": 3},
		RoutesByFramework: map[string]int{"gin": 3},
	}

	err := Write(&buf, result, FormatText, "1.0.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "ERROR") {
		t.Errorf("output should contain ERROR: %s", output)
	}
	if !strings.Contains(output, "Duplicate") {
		t.Errorf("output should mention duplicate: %s", output)
	}
}

func TestWriteText_WithWarnings(t *testing.T) {
	var buf bytes.Buffer
	result := analyzer.Result{
		TotalRoutes: 2,
		Issues: []analyzer.Issue{
			{
				Type:     analyzer.IssueConflict,
				Severity: analyzer.SeverityWarning,
				Message:  "Potential conflict",
				Routes: []parser.Route{
					{Method: "GET", Pattern: "/users/{id}", File: "a.go", Line: 1},
				},
			},
		},
		RoutesByMethod:    map[string]int{"GET": 2},
		RoutesByFramework: map[string]int{"gin": 2},
	}

	err := Write(&buf, result, FormatText, "1.0.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "WARN") {
		t.Errorf("output should contain WARN: %s", output)
	}
}

func TestWriteText_WithInfo(t *testing.T) {
	var buf bytes.Buffer
	result := analyzer.Result{
		TotalRoutes: 1,
		Issues: []analyzer.Issue{
			{
				Type:     analyzer.IssueMissingMethod,
				Severity: analyzer.SeverityInfo,
				Message:  "Missing DELETE",
			},
		},
		RoutesByMethod:    map[string]int{"GET": 1},
		RoutesByFramework: map[string]int{"gin": 1},
	}

	err := Write(&buf, result, FormatText, "1.0.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "INFO") {
		t.Errorf("output should contain INFO: %s", output)
	}
}

func TestWriteText_Summary(t *testing.T) {
	var buf bytes.Buffer
	result := analyzer.Result{
		TotalRoutes: 5,
		Issues: []analyzer.Issue{
			{Severity: analyzer.SeverityError, Message: "err1"},
			{Severity: analyzer.SeverityWarning, Message: "warn1"},
			{Severity: analyzer.SeverityWarning, Message: "warn2"},
			{Severity: analyzer.SeverityInfo, Message: "info1"},
		},
		RoutesByMethod:    map[string]int{},
		RoutesByFramework: map[string]int{},
	}

	err := Write(&buf, result, FormatText, "1.0.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "1 errors") {
		t.Errorf("summary should show 1 error: %s", output)
	}
	if !strings.Contains(output, "2 warnings") {
		t.Errorf("summary should show 2 warnings: %s", output)
	}
}

func TestWriteJSON_NoIssues(t *testing.T) {
	var buf bytes.Buffer
	result := analyzer.Result{
		TotalRoutes:       3,
		RoutesByMethod:    map[string]int{"GET": 3},
		RoutesByFramework: map[string]int{"gin": 3},
	}

	err := Write(&buf, result, FormatJSON, "1.0.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var out JSONOutput
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if out.Version != "1.0.0" {
		t.Errorf("version = %q, want 1.0.0", out.Version)
	}
	if out.TotalRoutes != 3 {
		t.Errorf("total_routes = %d, want 3", out.TotalRoutes)
	}
	if out.Summary.Errors != 0 {
		t.Errorf("errors = %d, want 0", out.Summary.Errors)
	}

	// Verify issues is [] not null
	if !strings.Contains(buf.String(), `"issues": []`) {
		t.Error("issues should be empty array [], not null")
	}
}

func TestWriteJSON_WithIssues(t *testing.T) {
	var buf bytes.Buffer
	result := analyzer.Result{
		TotalRoutes: 2,
		Issues: []analyzer.Issue{
			{
				Type:     analyzer.IssueDuplicate,
				Severity: analyzer.SeverityError,
				Message:  "Duplicate",
				Routes: []parser.Route{
					{Method: "GET", Pattern: "/a", File: "x.go", Line: 1, Framework: "gin"},
				},
			},
		},
		RoutesByMethod:    map[string]int{"GET": 2},
		RoutesByFramework: map[string]int{"gin": 2},
	}

	err := Write(&buf, result, FormatJSON, "1.0.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var out JSONOutput
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if len(out.Issues) != 1 {
		t.Fatalf("expected 1 issue, got %d", len(out.Issues))
	}
	if out.Issues[0].Type != "duplicate" {
		t.Errorf("type = %q, want duplicate", out.Issues[0].Type)
	}
	if out.Summary.Errors != 1 {
		t.Errorf("errors = %d, want 1", out.Summary.Errors)
	}
}

func TestWriteJSON_RouteDetails(t *testing.T) {
	var buf bytes.Buffer
	result := analyzer.Result{
		TotalRoutes: 1,
		Issues: []analyzer.Issue{
			{
				Type:     analyzer.IssueConflict,
				Severity: analyzer.SeverityWarning,
				Message:  "Conflict",
				Routes: []parser.Route{
					{Method: "GET", Pattern: "/users/{id}", File: "main.go", Line: 10, Framework: "gin"},
					{Method: "GET", Pattern: "/users/admin", File: "main.go", Line: 15, Framework: "gin"},
				},
			},
		},
		RoutesByMethod:    map[string]int{"GET": 1},
		RoutesByFramework: map[string]int{"gin": 1},
	}

	err := Write(&buf, result, FormatJSON, "1.0.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var out JSONOutput
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if len(out.Issues[0].Routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(out.Issues[0].Routes))
	}
	if out.Issues[0].Routes[0].Framework != "gin" {
		t.Errorf("framework = %q, want gin", out.Issues[0].Routes[0].Framework)
	}
}

func TestWriteRouteList(t *testing.T) {
	var buf bytes.Buffer
	routes := []parser.Route{
		{Method: "GET", Pattern: "/users", File: "a.go", Line: 1, Framework: "gin"},
		{Method: "POST", Pattern: "/users", File: "a.go", Line: 2, Framework: "gin"},
	}

	WriteRouteList(&buf, routes)
	output := buf.String()

	if !strings.Contains(output, "2 routes") {
		t.Errorf("should mention 2 routes: %s", output)
	}
	if !strings.Contains(output, "GET") {
		t.Errorf("should contain GET: %s", output)
	}
	if !strings.Contains(output, "POST") {
		t.Errorf("should contain POST: %s", output)
	}
}

func TestWriteJSON_MethodCounts(t *testing.T) {
	var buf bytes.Buffer
	result := analyzer.Result{
		TotalRoutes:       3,
		RoutesByMethod:    map[string]int{"GET": 2, "POST": 1},
		RoutesByFramework: map[string]int{"gin": 2, "express": 1},
	}

	err := Write(&buf, result, FormatJSON, "1.0.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var out JSONOutput
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	if out.RoutesByMethod["GET"] != 2 {
		t.Errorf("GET count = %d, want 2", out.RoutesByMethod["GET"])
	}
	if out.RoutesByFramework["express"] != 1 {
		t.Errorf("express count = %d, want 1", out.RoutesByFramework["express"])
	}
}
