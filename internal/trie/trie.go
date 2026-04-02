// Package trie provides a route trie for conflict detection.
package trie

import (
	"strings"

	"github.com/JSLEEKR/routecheck/internal/parser"
)

// Node represents a node in the route trie.
type Node struct {
	// Segment is the path segment this node represents.
	Segment string

	// IsParam is true if this segment is a parameter (e.g., {id}).
	IsParam bool

	// ParamName is the parameter name without braces.
	ParamName string

	// Children maps static segment names to child nodes.
	Children map[string]*Node

	// ParamChild is the child node for parameter segments (at most one).
	ParamChild *Node

	// Routes holds the routes that terminate at this node, keyed by method.
	Routes map[string][]parser.Route
}

// Trie is a route trie that holds all parsed routes.
type Trie struct {
	Root *Node
}

// New creates a new empty route trie.
func New() *Trie {
	return &Trie{
		Root: newNode(""),
	}
}

func newNode(segment string) *Node {
	isParam := strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}")
	paramName := ""
	if isParam {
		paramName = segment[1 : len(segment)-1]
	}

	return &Node{
		Segment:   segment,
		IsParam:   isParam,
		ParamName: paramName,
		Children:  make(map[string]*Node),
		Routes:    make(map[string][]parser.Route),
	}
}

// Insert adds a route to the trie.
func (t *Trie) Insert(route parser.Route) {
	segments := splitPath(route.Pattern)
	node := t.Root

	for _, seg := range segments {
		isParam := strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}")

		if isParam {
			if node.ParamChild == nil {
				node.ParamChild = newNode(seg)
			}
			node = node.ParamChild
		} else {
			child, ok := node.Children[seg]
			if !ok {
				child = newNode(seg)
				node.Children[seg] = child
			}
			node = child
		}
	}

	// Add route at the terminal node
	node.Routes[route.Method] = append(node.Routes[route.Method], route)
}

// InsertAll adds multiple routes to the trie.
func (t *Trie) InsertAll(routes []parser.Route) {
	for _, r := range routes {
		t.Insert(r)
	}
}

// AllRoutes returns all routes in the trie via DFS.
func (t *Trie) AllRoutes() []parser.Route {
	var routes []parser.Route
	t.walk(t.Root, func(n *Node) {
		for _, rs := range n.Routes {
			routes = append(routes, rs...)
		}
	})
	return routes
}

// walk performs a depth-first traversal of the trie.
func (t *Trie) walk(node *Node, fn func(*Node)) {
	if node == nil {
		return
	}
	fn(node)
	for _, child := range node.Children {
		t.walk(child, fn)
	}
	if node.ParamChild != nil {
		t.walk(node.ParamChild, fn)
	}
}

// splitPath splits a route pattern into segments.
// "/users/{id}/posts" -> ["users", "{id}", "posts"]
func splitPath(pattern string) []string {
	pattern = strings.Trim(pattern, "/")
	if pattern == "" {
		return nil
	}
	return strings.Split(pattern, "/")
}

// PathSegments exports splitPath for use by analyzer.
func PathSegments(pattern string) []string {
	return splitPath(pattern)
}
