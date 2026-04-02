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

func TestChiParser_Parse_NestedRouteGroup(t *testing.T) {
	content := []byte(`
package main
import "github.com/go-chi/chi/v5"
func main() {
	r := chi.NewRouter()
	r.Route("/api", func(r chi.Router) {
		r.Get("/inside", insideHandler)
	})
	r.Get("/outside", outsideHandler)
}
`)
	p := &ChiParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(result.Routes))
	}

	if result.Routes[0].Pattern != "/api/inside" {
		t.Errorf("route 0: pattern = %q, want /api/inside", result.Routes[0].Pattern)
	}
	if result.Routes[1].Pattern != "/outside" {
		t.Errorf("route 1: pattern = %q, want /outside", result.Routes[1].Pattern)
	}
}

func TestChiParser_Parse_DeeplyNestedRouteGroup(t *testing.T) {
	content := []byte(`
package main
import "github.com/go-chi/chi/v5"
func main() {
	r := chi.NewRouter()
	r.Route("/api", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Get("/users", listUsers)
		})
		r.Get("/health", healthCheck)
	})
	r.Get("/root", rootHandler)
}
`)
	p := &ChiParser{}
	result := p.Parse("main.go", content)

	if len(result.Routes) != 3 {
		t.Fatalf("expected 3 routes, got %d", len(result.Routes))
	}

	if result.Routes[0].Pattern != "/api/v1/users" {
		t.Errorf("route 0: pattern = %q, want /api/v1/users", result.Routes[0].Pattern)
	}
	if result.Routes[1].Pattern != "/api/health" {
		t.Errorf("route 1: pattern = %q, want /api/health", result.Routes[1].Pattern)
	}
	if result.Routes[2].Pattern != "/root" {
		t.Errorf("route 2: pattern = %q, want /root", result.Routes[2].Pattern)
	}
}

func TestCountStructuralBraces(t *testing.T) {
	tests := []struct {
		line   string
		target byte
		want   int
	}{
		{`r.Get("/users/{id}", handler)`, '{', 0},     // brace inside string literal = not structural
		{`r.Get("/users/{id:[0-9]+}", h)`, '{', 0},   // regex constraint brace in string
		{`func main() {`, '{', 1},
		{`}`, '}', 1},
		{`r.Route("/api", func(r chi.Router) {`, '{', 1},
		{`})`, '}', 1},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			got := countStructuralBraces(tt.line, tt.target)
			if got != tt.want {
				t.Errorf("countStructuralBraces(%q, %q) = %d, want %d", tt.line, string(tt.target), got, tt.want)
			}
		})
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
