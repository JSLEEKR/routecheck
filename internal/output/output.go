// Package output formats analysis results for display.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/JSLEEKR/routecheck/internal/analyzer"
	"github.com/JSLEEKR/routecheck/internal/parser"
)

// Format represents the output format.
type Format string

const (
	FormatText Format = "text"
	FormatJSON Format = "json"
)

// JSONOutput is the structured JSON output.
type JSONOutput struct {
	Version     string            `json:"version"`
	TotalRoutes int               `json:"total_routes"`
	Issues      []JSONIssue       `json:"issues"`
	Summary     JSONSummary       `json:"summary"`
	RoutesByMethod    map[string]int `json:"routes_by_method"`
	RoutesByFramework map[string]int `json:"routes_by_framework"`
}

// JSONIssue is the JSON representation of an issue.
type JSONIssue struct {
	Type     string       `json:"type"`
	Severity string       `json:"severity"`
	Message  string       `json:"message"`
	Routes   []JSONRoute  `json:"routes"`
}

// JSONRoute is a route reference in JSON output.
type JSONRoute struct {
	Method    string `json:"method"`
	Pattern   string `json:"pattern"`
	File      string `json:"file"`
	Line      int    `json:"line"`
	Framework string `json:"framework"`
}

// JSONSummary holds issue counts.
type JSONSummary struct {
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
	Info     int `json:"info"`
}

// Write formats and writes the analysis result to the given writer.
func Write(w io.Writer, result analyzer.Result, format Format, version string) error {
	switch format {
	case FormatJSON:
		return writeJSON(w, result, version)
	default:
		return writeText(w, result)
	}
}

func writeJSON(w io.Writer, result analyzer.Result, version string) error {
	out := JSONOutput{
		Version:           version,
		TotalRoutes:       result.TotalRoutes,
		RoutesByMethod:    result.RoutesByMethod,
		RoutesByFramework: result.RoutesByFramework,
		Summary: JSONSummary{
			Errors:   result.ErrorCount(),
			Warnings: result.WarningCount(),
			Info:     len(result.Issues) - result.ErrorCount() - result.WarningCount(),
		},
	}

	// Initialize to empty slice to emit [] instead of null in JSON
	out.Issues = []JSONIssue{}

	for _, issue := range result.Issues {
		ji := JSONIssue{
			Type:     string(issue.Type),
			Severity: string(issue.Severity),
			Message:  issue.Message,
		}
		for _, r := range issue.Routes {
			ji.Routes = append(ji.Routes, JSONRoute{
				Method:    r.Method,
				Pattern:   r.Pattern,
				File:      r.File,
				Line:      r.Line,
				Framework: r.Framework,
			})
		}
		out.Issues = append(out.Issues, ji)
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}

func writeText(w io.Writer, result analyzer.Result) error {
	// Header
	fmt.Fprintf(w, "routecheck: scanned %d routes\n", result.TotalRoutes)
	fmt.Fprintln(w, strings.Repeat("-", 60))

	if len(result.Issues) == 0 {
		fmt.Fprintln(w, "No issues found.")
		return nil
	}

	// Group by severity
	var errors, warnings, infos []analyzer.Issue
	for _, issue := range result.Issues {
		switch issue.Severity {
		case analyzer.SeverityError:
			errors = append(errors, issue)
		case analyzer.SeverityWarning:
			warnings = append(warnings, issue)
		case analyzer.SeverityInfo:
			infos = append(infos, issue)
		}
	}

	if len(errors) > 0 {
		fmt.Fprintf(w, "\nERRORS (%d):\n", len(errors))
		for _, issue := range errors {
			writeTextIssue(w, issue, "  ")
		}
	}

	if len(warnings) > 0 {
		fmt.Fprintf(w, "\nWARNINGS (%d):\n", len(warnings))
		for _, issue := range warnings {
			writeTextIssue(w, issue, "  ")
		}
	}

	if len(infos) > 0 {
		fmt.Fprintf(w, "\nINFO (%d):\n", len(infos))
		for _, issue := range infos {
			writeTextIssue(w, issue, "  ")
		}
	}

	// Summary
	fmt.Fprintln(w, strings.Repeat("-", 60))
	fmt.Fprintf(w, "Summary: %d errors, %d warnings, %d info\n",
		len(errors), len(warnings), len(infos))

	return nil
}

func writeTextIssue(w io.Writer, issue analyzer.Issue, indent string) {
	icon := issueIcon(issue.Severity)
	fmt.Fprintf(w, "%s%s %s\n", indent, icon, issue.Message)
	for _, r := range issue.Routes {
		fmt.Fprintf(w, "%s    -> %s %s (%s:%d)\n", indent, r.Method, r.Pattern, r.File, r.Line)
	}
}

func issueIcon(severity analyzer.Severity) string {
	switch severity {
	case analyzer.SeverityError:
		return "[ERROR]"
	case analyzer.SeverityWarning:
		return "[WARN]"
	case analyzer.SeverityInfo:
		return "[INFO]"
	default:
		return "[?]"
	}
}

// WriteRouteList outputs a plain list of discovered routes.
func WriteRouteList(w io.Writer, routes []parser.Route) {
	fmt.Fprintf(w, "Discovered %d routes:\n", len(routes))
	for _, r := range routes {
		fmt.Fprintf(w, "  %-7s %-40s %s:%d (%s)\n", r.Method, r.Pattern, r.File, r.Line, r.Framework)
	}
}
