package parser

import (
	"testing"
)

func TestChiParser_Name(t *testing.T) {
	p := &ChiParser{}
	if got := p.Name(); got != "chi" {
		t.Errorf("Name() = %q, want %q", got, "chi")
	}
}

func TestChiParser_Parse_BasicRoutes(t *testing.T) {
	content := []byte(`
package main
import "github.com/go-chi/chi/v5"
func main() {
	r := chi.NewRouter()
	r.Get("/users", listUsers)
	r.Post("/users", createUser)
	r.Put("/users/{id}", updateUser)
	r.Delete("/users/{id}", deleteUser)
	r.Patch("/users/{id}", patchUser)
}
`)
	p := &ChiParser{}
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

func TestChiParser_Parse_RegexConstraint(t *testing.T) {
	content := []byte(`
package main
import "github.com/go-chi/chi/v5"
func main() {
	r := chi.NewRouter()
	r.Get("/users/{id:[0-9]+}", getUser)
}
`)
	p := &ChiParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
	if result.Routes[0].Pattern != "/users/{id}" {
		t.Errorf("pattern = %q, want /users/{id} (regex stripped)", result.Routes[0].Pattern)
	}
}

func TestChiParser_Parse_Handle(t *testing.T) {
	content := []byte(`
package main
import "github.com/go-chi/chi/v5"
func main() {
	r := chi.NewRouter()
	r.Handle("/static", fileServer)
}
`)
	p := &ChiParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
	if result.Routes[0].Method != "ALL" {
		t.Errorf("method = %q, want ALL", result.Routes[0].Method)
	}
}

func TestChiParser_Parse_Method(t *testing.T) {
	content := []byte(`
package main
import "github.com/go-chi/chi/v5"
func main() {
	r := chi.NewRouter()
	r.Method("CUSTOM", "/special", handler)
}
`)
	p := &ChiParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
	if result.Routes[0].Method != "CUSTOM" {
		t.Errorf("method = %q, want CUSTOM", result.Routes[0].Method)
	}
}

func TestChiParser_Parse_SkipsComments(t *testing.T) {
	content := []byte(`
package main
import "github.com/go-chi/chi/v5"
func main() {
	r := chi.NewRouter()
	// r.Get("/commented", handler)
	r.Get("/real", handler)
}
`)
	p := &ChiParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
}

func TestChiParser_Parse_Handler(t *testing.T) {
	content := []byte(`
package main
import "github.com/go-chi/chi/v5"
func main() {
	r := chi.NewRouter()
	r.Get("/users", ctrl.ListUsers)
}
`)
	p := &ChiParser{}
	result := p.Parse("main.go", content)

	if result.Routes[0].Handler != "ctrl.ListUsers" {
		t.Errorf("handler = %q, want ctrl.ListUsers", result.Routes[0].Handler)
	}
}

func TestChiParser_Parse_HeadAndOptions(t *testing.T) {
	content := []byte(`
package main
import "github.com/go-chi/chi/v5"
func main() {
	r := chi.NewRouter()
	r.Head("/health", healthHead)
	r.Options("/cors", corsHandler)
	r.Connect("/tunnel", tunnelHandler)
	r.Trace("/debug", debugHandler)
}
`)
	p := &ChiParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 4 {
		t.Fatalf("expected 4 routes, got %d", len(result.Routes))
	}
}

func TestChiParser_Parse_EmptyContent(t *testing.T) {
	p := &ChiParser{}
	result := p.Parse("empty.go", []byte(""))
	if len(result.Routes) != 0 {
		t.Errorf("expected 0 routes, got %d", len(result.Routes))
	}
}

func TestNormalizeChiPattern(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"/users/{id}", "/users/{id}"},
		{"/users/{id:[0-9]+}", "/users/{id}"},
		{"users", "/users"},
		{"/users/", "/users"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := normalizeChiPattern(tt.input); got != tt.want {
				t.Errorf("normalizeChiPattern(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestDetectChi(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{"chi v5", `import "github.com/go-chi/chi/v5"`, true},
		{"chi", `import "github.com/go-chi/chi"`, true},
		{"chi.NewRouter", "r := chi.NewRouter()", true},
		{"no chi", "import net/http", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectChi([]byte(tt.content)); got != tt.want {
				t.Errorf("DetectChi() = %v, want %v", got, tt.want)
			}
		})
	}
}
