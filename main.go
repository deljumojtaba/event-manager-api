package main

import (
	"log"
	"os"
	"strings"

	"github.com/deljumojtaba/event-manager-api/db"
	"github.com/deljumojtaba/event-manager-api/handlers"
	"github.com/deljumojtaba/event-manager-api/models"
	"github.com/deljumojtaba/event-manager-api/routes"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

const (
	defaultPort           = ":8080"
	defaultTrustedProxies = "127.0.0.1"
)

// GetEnv returns the environment variable value or fallback if not found.
func GetEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return strings.TrimSpace(v)
	}
	return fallback
}

func loadEnv() {
	if err := godotenv.Load(".env", ".env.local"); err != nil {
		log.Printf("No .env files loaded: %v", err)
	}
}

func initDB() {
	if err := db.InitDB(); err != nil {
		log.Fatalf("DB initialization failed: %v", err)
	}

	if err := db.Migrate(); err != nil {
		log.Fatalf("DB migration failed: %v", err)
	}
}

func configureProxies(r *gin.Engine) {
	proxies := strings.Split(GetEnv("TRUSTED_PROXIES", defaultTrustedProxies), ",")
	if err := r.SetTrustedProxies(proxies); err != nil {
		log.Printf("Failed to set trusted proxies: %v", err)
	}
}

func main() {
	// Load environment variables
	loadEnv()

	// Initialize database
	initDB()
	defer db.Close()

	// Create server instance
	// Set Gin mode (debug for local, release for prod)
	mode := os.Getenv("GIN_MODE")
	if mode == "" {
		mode = gin.DebugMode
	}
	gin.SetMode(mode)
	server := gin.New()
	server.Use(gin.Logger(), gin.Recovery())

	configureProxies(server)

	// Health check route
	server.GET("/", func(c *gin.Context) {
		c.String(200, "Hello, World!")
	})

	// Ensure DB initialized
	if db.DB == nil {
		log.Fatal("Database not initialized; cannot start server")
	}

	// Repositories & Handlers
	eventRepo := models.NewEventRepository(db.DB)
	eventHandler := handlers.NewEventHandler(eventRepo)
	routes.RegisterEventRoutes(server, eventHandler)

	userRepo := models.NewUserRepository(db.DB)
	userHandler := handlers.NewUserHandler(userRepo)
	routes.RegisterUserRoutes(server, userHandler)

	// Start server
	port := GetEnv("PORT", defaultPort)
	if err := server.Run(":" + port); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
