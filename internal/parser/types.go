// Package parser provides route definition extraction from source files.
package parser

// Route represents a parsed API route definition.
type Route struct {
	Method    string `json:"method"`
	Pattern   string `json:"pattern"`
	Handler   string `json:"handler,omitempty"`
	File      string `json:"file"`
	Line      int    `json:"line"`
	Framework string `json:"framework"`
}

// ParseResult holds the output of parsing a single file.
type ParseResult struct {
	Routes []Route
	Errors []ParseError
}

// ParseError describes a problem encountered during parsing.
type ParseError struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

// Parser is the interface that framework-specific parsers implement.
type Parser interface {
	// Name returns the framework name (e.g. "express", "gin").
	Name() string
	// Parse extracts routes from the given file content.
	Parse(filename string, content []byte) ParseResult
}
