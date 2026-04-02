package parser

import (
	"testing"
)

func TestGinParser_Name(t *testing.T) {
	p := &GinParser{}
	if got := p.Name(); got != "gin" {
		t.Errorf("Name() = %q, want %q", got, "gin")
	}
}

func TestGinParser_Parse_BasicRoutes(t *testing.T) {
	content := []byte(`
package main
import "github.com/gin-gonic/gin"
func main() {
	r := gin.Default()
	r.GET("/users", listUsers)
	r.POST("/users", createUser)
	r.PUT("/users/:id", updateUser)
	r.DELETE("/users/:id", deleteUser)
	r.PATCH("/users/:id", patchUser)
}
`)
	p := &GinParser{}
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

func TestGinParser_Parse_Group(t *testing.T) {
	content := []byte(`
package main
import "github.com/gin-gonic/gin"
func main() {
	r := gin.Default()
	api := r.Group("/api")
	v1 := api.Group("/v1")
	v1.GET("/users", listUsers)
	v1.POST("/users", createUser)
}
`)
	p := &GinParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(result.Routes))
	}

	if result.Routes[0].Pattern != "/api/v1/users" {
		t.Errorf("pattern = %q, want /api/v1/users", result.Routes[0].Pattern)
	}
}

func TestGinParser_Parse_Any(t *testing.T) {
	content := []byte(`
package main
import "github.com/gin-gonic/gin"
func main() {
	r := gin.Default()
	r.Any("/health", healthCheck)
}
`)
	p := &GinParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
	if result.Routes[0].Method != "ALL" {
		t.Errorf("method = %q, want ALL", result.Routes[0].Method)
	}
}

func TestGinParser_Parse_WildcardParam(t *testing.T) {
	content := []byte(`
package main
import "github.com/gin-gonic/gin"
func main() {
	r := gin.Default()
	r.GET("/files/*filepath", serveFiles)
}
`)
	p := &GinParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
	if result.Routes[0].Pattern != "/files/{filepath}" {
		t.Errorf("pattern = %q, want /files/{filepath}", result.Routes[0].Pattern)
	}
}

func TestGinParser_Parse_SkipsComments(t *testing.T) {
	content := []byte(`
package main
import "github.com/gin-gonic/gin"
func main() {
	r := gin.Default()
	// r.GET("/commented", handler)
	r.GET("/real", handler)
}
`)
	p := &GinParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
}

func TestGinParser_Parse_Handler(t *testing.T) {
	content := []byte(`
package main
import "github.com/gin-gonic/gin"
func main() {
	r := gin.Default()
	r.GET("/users", ctrl.ListUsers)
}
`)
	p := &GinParser{}
	result := p.Parse("main.go", content)

	if result.Routes[0].Handler != "ctrl.ListUsers" {
		t.Errorf("handler = %q, want ctrl.ListUsers", result.Routes[0].Handler)
	}
}

func TestGinParser_Parse_Framework(t *testing.T) {
	content := []byte(`
package main
import "github.com/gin-gonic/gin"
func main() {
	r := gin.Default()
	r.GET("/test", handler)
}
`)
	p := &GinParser{}
	result := p.Parse("main.go", content)
	if result.Routes[0].Framework != "gin" {
		t.Errorf("framework = %q, want gin", result.Routes[0].Framework)
	}
}

func TestGinParser_Parse_Handle(t *testing.T) {
	content := []byte(`
package main
import "github.com/gin-gonic/gin"
func main() {
	r := gin.Default()
	r.Handle("GET", "/users", listUsers)
	r.Handle("POST", "/users", createUser)
}
`)
	p := &GinParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(result.Routes))
	}
	if result.Routes[0].Method != "GET" {
		t.Errorf("route 0: method = %q, want GET", result.Routes[0].Method)
	}
	if result.Routes[0].Pattern != "/users" {
		t.Errorf("route 0: pattern = %q, want /users", result.Routes[0].Pattern)
	}
	if result.Routes[1].Method != "POST" {
		t.Errorf("route 1: method = %q, want POST", result.Routes[1].Method)
	}
}

func TestGinParser_Parse_EmptyContent(t *testing.T) {
	p := &GinParser{}
	result := p.Parse("empty.go", []byte(""))
	if len(result.Routes) != 0 {
		t.Errorf("expected 0 routes, got %d", len(result.Routes))
	}
}

func TestNormalizeGinPattern(t *testing.T) {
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
			if got := normalizeGinPattern(tt.input); got != tt.want {
				t.Errorf("normalizeGinPattern(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestDetectGin(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{"import gin", `import "github.com/gin-gonic/gin"`, true},
		{"gin.Default", "r := gin.Default()", true},
		{"gin.New", "r := gin.New()", true},
		{"no gin", "import net/http", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectGin([]byte(tt.content)); got != tt.want {
				t.Errorf("DetectGin() = %v, want %v", got, tt.want)
			}
		})
	}
}
