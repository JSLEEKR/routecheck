package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	r := chi.NewRouter()

	// Basic routes
	r.Get("/health", healthCheck)
	r.Get("/users", listUsers)
	r.Post("/users", createUsers)
	r.Get("/users/{id}", getUser)
	r.Put("/users/{id}", updateUser)
	r.Delete("/users/{id}", deleteUser)

	// Grouped routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/products", listProducts)
		r.Post("/products", createProduct)
		r.Get("/products/{id}", getProduct)
	})

	// Conflict: different param
	r.Get("/users/{userId}", getUserConflict)

	// Duplicate
	r.Get("/health", healthCheckDuplicate)

	// Handle (all methods)
	r.Handle("/static", http.FileServer(http.Dir("./static")))

	http.ListenAndServe(":8080", r)
}
