package main

import "github.com/labstack/echo/v4"

func main() {
	e := echo.New()

	// Basic routes
	e.GET("/health", healthCheck)
	e.GET("/users", listUsers)
	e.POST("/users", createUser)
	e.GET("/users/:id", getUser)
	e.PUT("/users/:id", updateUser)
	e.DELETE("/users/:id", deleteUser)

	// Grouped routes
	api := e.Group("/api")
	v1 := api.Group("/v1")
	v1.GET("/products", listProducts)
	v1.POST("/products", createProduct)
	v1.GET("/products/:id", getProduct)

	// Conflict
	e.GET("/users/:userId", getUserConflict)

	// Duplicate
	e.GET("/health", healthCheckDuplicate)

	e.Start(":8080")
}
