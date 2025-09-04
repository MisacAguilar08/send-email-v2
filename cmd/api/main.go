package main

import (
	"log"
	"os"

	"hexagonal-service/internal/infrastructure/http"
	"hexagonal-service/pkg/hexagonal"

	"github.com/gin-gonic/gin"
)

func main() {
	// Configuración del servicio
	config := hexagonal.ServiceConfig{
		NATSUrl: getEnv("NATS_URL", "nats://localhost:4222"),
		UseNATS: getEnv("USE_NATS", "false") == "true",
	}

	// Crear el servicio
	service, err := hexagonal.NewService(config)
	if err != nil {
		log.Fatalf("Failed to create service: %v", err)
	}
	defer service.Close()

	// Configurar Gin
	router := gin.Default()

	// Middleware básico
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Crear y registrar el handler de usuarios
	userHandler := http.NewUserHandler(service.UserService)
	userHandler.RegisterRoutes(router)

	// Iniciar el servidor
	port := getEnv("PORT", "8080")
	log.Printf("Starting server on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// getEnv obtiene una variable de entorno con un valor por defecto
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
