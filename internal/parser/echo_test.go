package parser

import (
	"testing"
)

func TestEchoParser_Name(t *testing.T) {
	p := &EchoParser{}
	if got := p.Name(); got != "echo" {
		t.Errorf("Name() = %q, want %q", got, "echo")
	}
}

func TestEchoParser_Parse_BasicRoutes(t *testing.T) {
	content := []byte(`
package main
import "github.com/labstack/echo/v4"
func main() {
	e := echo.New()
	e.GET("/users", listUsers)
	e.POST("/users", createUser)
	e.PUT("/users/:id", updateUser)
	e.DELETE("/users/:id", deleteUser)
	e.PATCH("/users/:id", patchUser)
}
`)
	p := &EchoParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 5 {
		t.Fatalf("expected 5 routes, got %d", len(result.Routes))
	}

	expected := []struct {
		method  string
		pattern string
	}{
		{"GET", "/users"},
		{"POST", "/users"},
		{"PUT", "/users/{id}"},
		{"DELETE", "/users/{id}"},
		{"PATCH", "/users/{id}"},
	}

	for i, tt := range expected {
		if result.Routes[i].Method != tt.method {
			t.Errorf("route %d: method = %q, want %q", i, result.Routes[i].Method, tt.method)
		}
		if result.Routes[i].Pattern != tt.pattern {
			t.Errorf("route %d: pattern = %q, want %q", i, result.Routes[i].Pattern, tt.pattern)
		}
	}
}

func TestEchoParser_Parse_Group(t *testing.T) {
	content := []byte(`
package main
import "github.com/labstack/echo/v4"
func main() {
	e := echo.New()
	api := e.Group("/api")
	v1 := api.Group("/v1")
	v1.GET("/users", listUsers)
	v1.POST("/users", createUser)
}
`)
	p := &EchoParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(result.Routes))
	}

	if result.Routes[0].Pattern != "/api/v1/users" {
		t.Errorf("pattern = %q, want /api/v1/users", result.Routes[0].Pattern)
	}
}

func TestEchoParser_Parse_Any(t *testing.T) {
	content := []byte(`
package main
import "github.com/labstack/echo/v4"
func main() {
	e := echo.New()
	e.Any("/health", healthCheck)
}
`)
	p := &EchoParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
	if result.Routes[0].Method != "ALL" {
		t.Errorf("method = %q, want ALL", result.Routes[0].Method)
	}
}

func TestEchoParser_Parse_WildcardParam(t *testing.T) {
	content := []byte(`
package main
import "github.com/labstack/echo/v4"
func main() {
	e := echo.New()
	e.GET("/files/*filepath", serveFiles)
}
`)
	p := &EchoParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
	if result.Routes[0].Pattern != "/files/{filepath}" {
		t.Errorf("pattern = %q, want /files/{filepath}", result.Routes[0].Pattern)
	}
}

func TestEchoParser_Parse_SkipsComments(t *testing.T) {
	content := []byte(`
package main
import "github.com/labstack/echo/v4"
func main() {
	e := echo.New()
	// e.GET("/commented", handler)
	e.GET("/real", handler)
}
`)
	p := &EchoParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
}

func TestEchoParser_Parse_Handler(t *testing.T) {
	content := []byte(`
package main
import "github.com/labstack/echo/v4"
func main() {
	e := echo.New()
	e.GET("/users", ctrl.ListUsers)
}
`)
	p := &EchoParser{}
	result := p.Parse("main.go", content)

	if result.Routes[0].Handler != "ctrl.ListUsers" {
		t.Errorf("handler = %q, want ctrl.ListUsers", result.Routes[0].Handler)
	}
}

func TestEchoParser_Parse_Framework(t *testing.T) {
	content := []byte(`
package main
import "github.com/labstack/echo/v4"
func main() {
	e := echo.New()
	e.GET("/test", handler)
}
`)
	p := &EchoParser{}
	result := p.Parse("main.go", content)
	if result.Routes[0].Framework != "echo" {
		t.Errorf("framework = %q, want echo", result.Routes[0].Framework)
	}
}

func TestEchoParser_Parse_EmptyContent(t *testing.T) {
	p := &EchoParser{}
	result := p.Parse("empty.go", []byte(""))
	if len(result.Routes) != 0 {
		t.Errorf("expected 0 routes, got %d", len(result.Routes))
	}
}

func TestEchoParser_Parse_HeadAndOptions(t *testing.T) {
	content := []byte(`
package main
import "github.com/labstack/echo/v4"
func main() {
	e := echo.New()
	e.HEAD("/health", healthHead)
	e.OPTIONS("/cors", corsHandler)
}
`)
	p := &EchoParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(result.Routes))
	}
}

func TestNormalizeEchoPattern(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"/users/:id", "/users/{id}"},
		{"/files/*filepath", "/files/{filepath}"},
		{"/users", "/users"},
		{"users", "/users"},
		{"/users/", "/users"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := normalizeEchoPattern(tt.input); got != tt.want {
				t.Errorf("normalizeEchoPattern(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestDetectEcho(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{"echo v4", `import "github.com/labstack/echo/v4"`, true},
		{"echo", `import "github.com/labstack/echo"`, true},
		{"echo.New", "e := echo.New()", true},
		{"no echo", "import net/http", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectEcho([]byte(tt.content)); got != tt.want {
				t.Errorf("DetectEcho() = %v, want %v", got, tt.want)
			}
		})
	}
}
