package parser

import (
	"path/filepath"
	"strings"
)

// DetectFramework determines which parser to use for a given file.
// It uses both file extension and content-based detection.
func DetectFramework(filename string, content []byte) Parser {
	ext := strings.ToLower(filepath.Ext(filename))

	switch ext {
	case ".js", ".ts", ".mjs", ".cjs":
		if DetectExpress(content) {
			return &ExpressParser{}
		}
	case ".go":
		// Order matters: check more specific frameworks first
		if DetectChi(content) {
			return &ChiParser{}
		}
		if DetectEcho(content) {
			return &EchoParser{}
		}
		if DetectGin(content) {
			return &GinParser{}
		}
	case ".py":
		if DetectFastAPI(content) {
			return &FastAPIParser{}
		}
	}

	return nil
}

// DetectFrameworkByName returns a parser for the given framework name.
func DetectFrameworkByName(name string) Parser {
	switch strings.ToLower(name) {
	case "express":
		return &ExpressParser{}
	case "gin":
		return &GinParser{}
	case "fastapi":
		return &FastAPIParser{}
	case "chi":
		return &ChiParser{}
	case "echo":
		return &EchoParser{}
	default:
		return nil
	}
}

// AllParsers returns all available framework parsers.
func AllParsers() []Parser {
	return []Parser{
		&ExpressParser{},
		&GinParser{},
		&FastAPIParser{},
		&ChiParser{},
		&EchoParser{},
	}
}

// SupportedFrameworks returns the names of all supported frameworks.
func SupportedFrameworks() []string {
	return []string{"express", "gin", "fastapi", "chi", "echo"}
}
