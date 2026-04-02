package parser

import (
	"testing"
)

func TestExpressParser_Name(t *testing.T) {
	p := &ExpressParser{}
	if got := p.Name(); got != "express" {
		t.Errorf("Name() = %q, want %q", got, "express")
	}
}

func TestExpressParser_Parse_BasicRoutes(t *testing.T) {
	content := []byte(`
const express = require('express');
const app = express();
app.get('/users', listUsers);
app.post('/users', createUser);
app.put('/users/:id', updateUser);
app.delete('/users/:id', deleteUser);
app.patch('/users/:id', patchUser);
`)
	p := &ExpressParser{}
	result := p.Parse("test.js", content)

	if len(result.Routes) != 5 {
		t.Fatalf("expected 5 routes, got %d", len(result.Routes))
	}

	tests := []struct {
		method  string
		pattern string
	}{
		{"GET", "/users"},
		{"POST", "/users"},
		{"PUT", "/users/{id}"},
		{"DELETE", "/users/{id}"},
		{"PATCH", "/users/{id}"},
	}

	for i, tt := range tests {
		if result.Routes[i].Method != tt.method {
			t.Errorf("route %d: method = %q, want %q", i, result.Routes[i].Method, tt.method)
		}
		if result.Routes[i].Pattern != tt.pattern {
			t.Errorf("route %d: pattern = %q, want %q", i, result.Routes[i].Pattern, tt.pattern)
		}
	}
}

func TestExpressParser_Parse_Router(t *testing.T) {
	content := []byte(`
const express = require('express');
const router = express.Router();
router.get('/items', listItems);
router.post('/items', createItem);
`)
	p := &ExpressParser{}
	result := p.Parse("router.js", content)

	if len(result.Routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(result.Routes))
	}

	if result.Routes[0].Pattern != "/items" {
		t.Errorf("pattern = %q, want /items", result.Routes[0].Pattern)
	}
}

func TestExpressParser_Parse_UseMiddleware(t *testing.T) {
	content := []byte(`
const express = require('express');
const app = express();
app.use('/api', apiMiddleware);
`)
	p := &ExpressParser{}
	result := p.Parse("test.js", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
	if result.Routes[0].Method != "ALL" {
		t.Errorf("method = %q, want ALL", result.Routes[0].Method)
	}
}

func TestExpressParser_Parse_HeadAndOptions(t *testing.T) {
	content := []byte(`
const express = require('express');
const app = express();
app.head('/health', healthHead);
app.options('/cors', corsHandler);
app.all('/fallback', fallbackHandler);
`)
	p := &ExpressParser{}
	result := p.Parse("test.js", content)

	if len(result.Routes) != 3 {
		t.Fatalf("expected 3 routes, got %d", len(result.Routes))
	}

	if result.Routes[0].Method != "HEAD" {
		t.Errorf("method = %q, want HEAD", result.Routes[0].Method)
	}
	if result.Routes[1].Method != "OPTIONS" {
		t.Errorf("method = %q, want OPTIONS", result.Routes[1].Method)
	}
	if result.Routes[2].Method != "ALL" {
		t.Errorf("method = %q, want ALL", result.Routes[2].Method)
	}
}

func TestExpressParser_Parse_SkipsComments(t *testing.T) {
	content := []byte(`
const express = require('express');
const app = express();
// app.get('/commented', handler);
app.get('/real', handler);
`)
	p := &ExpressParser{}
	result := p.Parse("test.js", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
	if result.Routes[0].Pattern != "/real" {
		t.Errorf("pattern = %q, want /real", result.Routes[0].Pattern)
	}
}

func TestExpressParser_Parse_DoubleQuotes(t *testing.T) {
	content := []byte(`
const express = require('express');
const app = express();
app.get("/users", listUsers);
`)
	p := &ExpressParser{}
	result := p.Parse("test.js", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
}

func TestExpressParser_Parse_MultipleParams(t *testing.T) {
	content := []byte(`
const express = require('express');
const app = express();
app.get('/users/:userId/posts/:postId', handler);
`)
	p := &ExpressParser{}
	result := p.Parse("test.js", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
	if result.Routes[0].Pattern != "/users/{userId}/posts/{postId}" {
		t.Errorf("pattern = %q, want /users/{userId}/posts/{postId}", result.Routes[0].Pattern)
	}
}

func TestExpressParser_Parse_Handler(t *testing.T) {
	content := []byte(`
const express = require('express');
const app = express();
app.get('/users', controller.listUsers);
`)
	p := &ExpressParser{}
	result := p.Parse("test.js", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
	if result.Routes[0].Handler != "controller.listUsers" {
		t.Errorf("handler = %q, want controller.listUsers", result.Routes[0].Handler)
	}
}

func TestExpressParser_Parse_Framework(t *testing.T) {
	content := []byte(`
const express = require('express');
const app = express();
app.get('/test', handler);
`)
	p := &ExpressParser{}
	result := p.Parse("test.js", content)

	if result.Routes[0].Framework != "express" {
		t.Errorf("framework = %q, want express", result.Routes[0].Framework)
	}
}

func TestExpressParser_Parse_LineNumbers(t *testing.T) {
	content := []byte(`line1
line2
const express = require('express');
const app = express();
app.get('/test', handler);
`)
	p := &ExpressParser{}
	result := p.Parse("test.js", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
	if result.Routes[0].Line != 5 {
		t.Errorf("line = %d, want 5", result.Routes[0].Line)
	}
}

func TestExpressParser_Parse_EmptyContent(t *testing.T) {
	p := &ExpressParser{}
	result := p.Parse("empty.js", []byte(""))

	if len(result.Routes) != 0 {
		t.Errorf("expected 0 routes, got %d", len(result.Routes))
	}
}

func TestExpressParser_Parse_TrailingSlash(t *testing.T) {
	content := []byte(`
const express = require('express');
const app = express();
app.get('/users/', handler);
`)
	p := &ExpressParser{}
	result := p.Parse("test.js", content)

	if result.Routes[0].Pattern != "/users" {
		t.Errorf("pattern = %q, want /users (trailing slash stripped)", result.Routes[0].Pattern)
	}
}

func TestDetectExpress(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{"require single quotes", "const express = require('express');", true},
		{"require double quotes", `const express = require("express");`, true},
		{"import", "import express from 'express';", true},
		{"express()", "const app = express();", true},
		{"no express", "const app = http.createServer();", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectExpress([]byte(tt.content)); got != tt.want {
				t.Errorf("DetectExpress() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNormalizePattern(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"/users", "/users"},
		{"/users/:id", "/users/{id}"},
		{"/users/:id/posts/:postId", "/users/{id}/posts/{postId}"},
		{"users", "/users"},
		{"/users/", "/users"},
		{"/", "/"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := normalizePattern(tt.input); got != tt.want {
				t.Errorf("normalizePattern(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
