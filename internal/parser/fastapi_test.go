package parser

import (
	"testing"
)

func TestFastAPIParser_Name(t *testing.T) {
	p := &FastAPIParser{}
	if got := p.Name(); got != "fastapi" {
		t.Errorf("Name() = %q, want %q", got, "fastapi")
	}
}

func TestFastAPIParser_Parse_BasicRoutes(t *testing.T) {
	content := []byte(`
from fastapi import FastAPI
app = FastAPI()

@app.get("/users")
def list_users():
    return []

@app.post("/users")
def create_user():
    return {}

@app.put("/users/{user_id}")
def update_user(user_id: int):
    return {}

@app.delete("/users/{user_id}")
def delete_user(user_id: int):
    return {}
`)
	p := &FastAPIParser{}
	result := p.Parse("main.py", content)

	if len(result.Routes) != 4 {
		t.Fatalf("expected 4 routes, got %d", len(result.Routes))
	}

	expected := []struct {
		method  string
		pattern string
	}{
		{"GET", "/users"},
		{"POST", "/users"},
		{"PUT", "/users/{user_id}"},
		{"DELETE", "/users/{user_id}"},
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

func TestFastAPIParser_Parse_TypeAnnotation(t *testing.T) {
	content := []byte(`
from fastapi import FastAPI
app = FastAPI()

@app.get("/items/{item_id:int}")
def get_item(item_id: int):
    return {}
`)
	p := &FastAPIParser{}
	result := p.Parse("main.py", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
	if result.Routes[0].Pattern != "/items/{item_id}" {
		t.Errorf("pattern = %q, want /items/{item_id}", result.Routes[0].Pattern)
	}
}

func TestFastAPIParser_Parse_APIRoute(t *testing.T) {
	content := []byte(`
from fastapi import FastAPI
app = FastAPI()

@app.api_route("/multi", methods=["GET", "POST"])
def multi_handler():
    return {}
`)
	p := &FastAPIParser{}
	result := p.Parse("main.py", content)

	if len(result.Routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(result.Routes))
	}
	if result.Routes[0].Method != "GET" {
		t.Errorf("method = %q, want GET", result.Routes[0].Method)
	}
	if result.Routes[1].Method != "POST" {
		t.Errorf("method = %q, want POST", result.Routes[1].Method)
	}
}

func TestFastAPIParser_Parse_RouterPrefix(t *testing.T) {
	content := []byte(`
from fastapi import APIRouter
router = APIRouter(prefix="/items")

@router.get("/")
def list_items():
    return []

@router.get("/{id}")
def get_item(id: int):
    return {}
`)
	p := &FastAPIParser{}
	result := p.Parse("router.py", content)

	if len(result.Routes) != 2 {
		t.Fatalf("expected 2 routes, got %d", len(result.Routes))
	}
	if result.Routes[0].Pattern != "/items" {
		t.Errorf("pattern = %q, want /items", result.Routes[0].Pattern)
	}
	if result.Routes[1].Pattern != "/items/{id}" {
		t.Errorf("pattern = %q, want /items/{id}", result.Routes[1].Pattern)
	}
}

func TestFastAPIParser_Parse_Handler(t *testing.T) {
	content := []byte(`
from fastapi import FastAPI
app = FastAPI()

@app.get("/test")
def my_handler():
    return {}
`)
	p := &FastAPIParser{}
	result := p.Parse("main.py", content)

	if result.Routes[0].Handler != "my_handler" {
		t.Errorf("handler = %q, want my_handler", result.Routes[0].Handler)
	}
}

func TestFastAPIParser_Parse_AsyncHandler(t *testing.T) {
	content := []byte(`
from fastapi import FastAPI
app = FastAPI()

@app.get("/test")
async def my_async_handler():
    return {}
`)
	p := &FastAPIParser{}
	result := p.Parse("main.py", content)

	if result.Routes[0].Handler != "my_async_handler" {
		t.Errorf("handler = %q, want my_async_handler", result.Routes[0].Handler)
	}
}

func TestFastAPIParser_Parse_SkipsComments(t *testing.T) {
	content := []byte(`
from fastapi import FastAPI
app = FastAPI()

# @app.get("/commented")
@app.get("/real")
def handler():
    return {}
`)
	p := &FastAPIParser{}
	result := p.Parse("main.py", content)

	if len(result.Routes) != 1 {
		t.Fatalf("expected 1 route, got %d", len(result.Routes))
	}
}

func TestFastAPIParser_Parse_EmptyContent(t *testing.T) {
	p := &FastAPIParser{}
	result := p.Parse("empty.py", []byte(""))
	if len(result.Routes) != 0 {
		t.Errorf("expected 0 routes, got %d", len(result.Routes))
	}
}

func TestFastAPIParser_Parse_PatchAndHead(t *testing.T) {
	content := []byte(`
from fastapi import FastAPI
app = FastAPI()

@app.patch("/users/{id}")
def patch_user(id: int):
    return {}

@app.head("/health")
def health_head():
    return {}

@app.options("/cors")
def cors_options():
    return {}
`)
	p := &FastAPIParser{}
	result := p.Parse("main.py", content)

	if len(result.Routes) != 3 {
		t.Fatalf("expected 3 routes, got %d", len(result.Routes))
	}
	if result.Routes[0].Method != "PATCH" {
		t.Errorf("method = %q, want PATCH", result.Routes[0].Method)
	}
	if result.Routes[1].Method != "HEAD" {
		t.Errorf("method = %q, want HEAD", result.Routes[1].Method)
	}
	if result.Routes[2].Method != "OPTIONS" {
		t.Errorf("method = %q, want OPTIONS", result.Routes[2].Method)
	}
}

func TestNormalizeFastAPIPattern(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"/users/{id}", "/users/{id}"},
		{"/users/{id:int}", "/users/{id}"},
		{"/items/{item_id:path}", "/items/{item_id}"},
		{"users", "/users"},
		{"/users/", "/users"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := normalizeFastAPIPattern(tt.input); got != tt.want {
				t.Errorf("normalizeFastAPIPattern(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestDetectFastAPI(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    bool
	}{
		{"from fastapi", "from fastapi import FastAPI", true},
		{"import FastAPI", "import FastAPI", true},
		{"APIRouter", "APIRouter(prefix='/api')", true},
		{"no fastapi", "from flask import Flask", false},
		{"empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DetectFastAPI([]byte(tt.content)); got != tt.want {
				t.Errorf("DetectFastAPI() = %v, want %v", got, tt.want)
			}
		})
	}
}
