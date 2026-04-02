package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()

	// Basic routes
	r.GET("/health", healthCheck)
	r.GET("/users", listUsers)
	r.POST("/users", createUser)
	r.GET("/users/:id", getUser)
	r.PUT("/users/:id", updateUser)
	r.DELETE("/users/:id", deleteUser)

	// API group
	api := r.Group("/api")
	{
		v1 := api.Group("/v1")
		{
			v1.GET("/products", listProducts)
			v1.POST("/products", createProduct)
			v1.GET("/products/:id", getProduct)
		}
	}

	// Conflicting route
	r.GET("/users/:userId", getUserConflict)

	// Duplicate
	r.GET("/health", healthCheckDuplicate)

	r.Run(":8080")
}
