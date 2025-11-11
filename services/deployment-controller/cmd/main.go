package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/your-org/idp/deployment-controller/pkg/api"
	"github.com/your-org/idp/deployment-controller/pkg/config"
)

func main() {
	cfg := config.LoadConfig()

	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// API routes
	v1 := r.Group("/api/v1")
	{
		v1.POST("/deploy", api.HandleDeploy(cfg))
		v1.GET("/deployments", api.HandleListDeployments(cfg))
		v1.GET("/deployments/:id", api.HandleGetDeployment(cfg))
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}

	log.Printf("Starting deployment controller on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

