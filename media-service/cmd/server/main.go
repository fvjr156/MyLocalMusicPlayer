package main

import (
	"flag"
	"fmt"
	"log"
	_ "time"

	_ "github.com/gin-contrib/cors"

	"media-service/internal/config"
	"media-service/internal/controllers"
	"media-service/internal/routes"
	"media-service/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {

	forceRescan := flag.Bool("force-rescan", false, "Force rescan of music directory")
	flag.Parse()

	cfg := config.LoadConfig()

	redisCache, err := services.NewRedisCache(
		cfg.RedisHost,
		cfg.RedisPort,
		cfg.RedisPassword,
		cfg.RedisDB,
	)
	if err != nil {
		log.Printf("Warning: Failed to connect to Redis: %v", err)
		log.Println("Continuing without Redis cache. Full scan will be performed on every startup.")
		redisCache = nil
	}

	scanner := services.NewMusicScanner(cfg.MusicDirectory, redisCache)

	fmt.Println("Initializing music library...")
	fmt.Printf("Music directory: %s\n", cfg.MusicDirectory)

	if err := scanner.ScanDirectory(*forceRescan); err != nil {
		log.Fatalf("Failed to scan music directory: %v", err)
	}

	fmt.Printf("Library ready. Found %d albums with %d total tracks.\n",
		scanner.GetAlbumCount(),
		scanner.GetTotalTracks())

	apiController := controllers.NewAPIController(scanner)

	router := gin.Default()

	router.Use(func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		if origin == "http://192.168.8.127:5173" || origin == "http://localhost:5173" || origin == "http://localhost:3000" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
		}

		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	routes.SetupRoutes(router, apiController)

	serverAddr := fmt.Sprintf(":%s", cfg.Port)
	fmt.Printf("\nServer starting on http://localhost%s\n", serverAddr)
	fmt.Println("Available endpoints:")
	fmt.Println("  GET /api/albums - List all albums")
	fmt.Println("  GET /api/album/:hash - Get specific album")
	fmt.Println("  GET /api/album-art/:thumbKey - Get album art (JPEG)")
	fmt.Println("  GET /api/play/:hash - Stream audio (supports seeking)")
	fmt.Println("  GET /api/stats - Get library statistics")
	fmt.Println("  POST /api/admin/rescan - Force full rescan")
	fmt.Println("  GET /api/admin/cache/stats - Get cache statistics")
	fmt.Println("  POST /api/admin/cache/clear - Clear cache")
	fmt.Println("  GET /health - Health check")

	if err := router.Run(serverAddr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
