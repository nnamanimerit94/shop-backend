package main

import (
	"log"
	"os"

	"shopbackend/config"
	"shopbackend/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Loads .env into environment variables when running locally.
	// In production (Docker/hosting platform), env vars are usually set
	// directly by the platform, so a missing .env file here is fine.
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, reading from system environment")
	}

	config.ConnectDatabase()

	r := gin.Default()

	// Allow the frontend (served from the same origin or a different one)
	// to call this API with an Authorization header.
	r.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:    []string{"Origin", "Content-Type", "Authorization"},
	}))

	routes.SetupRoutes(r)

	// Serves the plain HTML/CSS/JS frontend from the static/ folder,
	// so the whole site — API and website — runs from one process.
	r.Static("/assets", "./static/assets")
	r.StaticFile("/", "./static/index.html")
	r.StaticFile("/admin", "./static/admin.html")
	r.NoRoute(func(c *gin.Context) {
		c.File("./static/index.html")
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("server running on port %s", port)
	r.Run(":" + port)
}
