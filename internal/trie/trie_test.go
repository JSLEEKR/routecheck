package trie

import (
	"testing"

	"github.com/JSLEEKR/routecheck/internal/parser"
)

func TestNew(t *testing.T) {
	tr := New()
	if tr.Root == nil {
		t.Fatal("root should not be nil")
	}
}

func TestInsert_StaticRoute(t *testing.T) {
	tr := New()
	tr.Insert(parser.Route{
		Method:  "GET",
		Pattern: "/users",
	})

	routes := tr.AllRoutes()
	if len(routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(routes))
	}
	if routes[0].Pattern != "/users" {
		t.Errorf("pattern = %q, want /users", routes[0].Pattern)
	}
}

func TestInsert_ParamRoute(t *testing.T) {
	tr := New()
	tr.Insert(parser.Route{
		Method:  "GET",
		Pattern: "/users/{id}",
	})

	routes := tr.AllRoutes()
	if len(routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(routes))
	}
}

func TestInsert_NestedRoute(t *testing.T) {
	tr := New()
	tr.Insert(parser.Route{
		Method:  "GET",
		Pattern: "/api/v1/users/{id}/posts",
	})

	routes := tr.AllRoutes()
	if len(routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(routes))
	}
}

func TestInsert_MultipleRoutes(t *testing.T) {
	tr := New()
	tr.Insert(parser.Route{Method: "GET", Pattern: "/users"})
	tr.Insert(parser.Route{Method: "POST", Pattern: "/users"})
	tr.Insert(parser.Route{Method: "GET", Pattern: "/users/{id}"})
	tr.Insert(parser.Route{Method: "GET", Pattern: "/products"})

	routes := tr.AllRoutes()
	if len(routes) != 4 {
		t.Fatalf("expected 4 routes, got %d", len(routes))
	}
}

func TestInsertAll(t *testing.T) {
	tr := New()
	routes := []parser.Route{
		{Method: "GET", Pattern: "/a"},
		{Method: "GET", Pattern: "/b"},
		{Method: "GET", Pattern: "/c"},
	}
	tr.InsertAll(routes)

	all := tr.AllRoutes()
	if len(all) != 3 {
		t.Fatalf("expected 3 routes, got %d", len(all))
	}
}

func TestInsert_RootRoute(t *testing.T) {
	tr := New()
	tr.Insert(parser.Route{Method: "GET", Pattern: "/"})

	routes := tr.AllRoutes()
	if len(routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(routes))
	}
}

func TestInsert_SamePathDifferentMethods(t *testing.T) {
	tr := New()
	tr.Insert(parser.Route{Method: "GET", Pattern: "/users"})
	tr.Insert(parser.Route{Method: "POST", Pattern: "/users"})

	// The node at /users should have both methods
	node := tr.Root.Children["users"]
	if node == nil {
		t.Fatal("users node should exist")
	}
	if len(node.Routes["GET"]) != 1 {
		t.Error("expected 1 GET route")
	}
	if len(node.Routes["POST"]) != 1 {
		t.Error("expected 1 POST route")
	}
}

func TestNode_IsParam(t *testing.T) {
	n := newNode("{id}")
	if !n.IsParam {
		t.Error("expected IsParam = true")
	}
	if n.ParamName != "id" {
		t.Errorf("paramName = %q, want id", n.ParamName)
	}
}

func TestNode_IsNotParam(t *testing.T) {
	n := newNode("users")
	if n.IsParam {
		t.Error("expected IsParam = false")
	}
	if n.ParamName != "" {
		t.Errorf("paramName = %q, want empty", n.ParamName)
	}
}

func TestPathSegments(t *testing.T) {
	tests := []struct {
		pattern  string
		expected []string
	}{
		{"/users", []string{"users"}},
		{"/users/{id}", []string{"users", "{id}"}},
		{"/api/v1/users", []string{"api", "v1", "users"}},
		{"/", nil},
		{"", nil},
	}

	for _, tt := range tests {
		t.Run(tt.pattern, func(t *testing.T) {
			got := PathSegments(tt.pattern)
			if len(got) != len(tt.expected) {
				t.Fatalf("PathSegments(%q) = %v, want %v", tt.pattern, got, tt.expected)
			}
			for i := range got {
				if got[i] != tt.expected[i] {
					t.Errorf("segment %d = %q, want %q", i, got[i], tt.expected[i])
				}
			}
		})
	}
}

func TestInsert_ParamChildShared(t *testing.T) {
	tr := New()
	tr.Insert(parser.Route{Method: "GET", Pattern: "/users/{id}"})
	tr.Insert(parser.Route{Method: "PUT", Pattern: "/users/{id}"})

	// Both should share the same param child node
	usersNode := tr.Root.Children["users"]
	if usersNode == nil {
		t.Fatal("users node should exist")
	}
	if usersNode.ParamChild == nil {
		t.Fatal("param child should exist")
	}
	if len(usersNode.ParamChild.Routes) != 2 {
		t.Errorf("expected 2 method entries, got %d", len(usersNode.ParamChild.Routes))
	}
}
