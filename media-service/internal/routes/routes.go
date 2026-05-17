package routes

import (
	"media-service/internal/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, apiController *controllers.APIController) {

	api := router.Group("/api")
	{
		api.GET("/albums", apiController.GetAlbums)
		api.GET("/album/:hash", apiController.GetAlbum)
		api.GET("/album-art/:thumbKey", apiController.GetAlbumArt)
		api.GET("/play/:hash", apiController.StreamTrack)
		api.GET("/stats", apiController.GetStats)
	}

	admin := router.Group("/api/admin")
	{
		admin.POST("/rescan", apiController.ForceRescan)
		admin.GET("/cache/stats", apiController.GetCacheStats)
		admin.POST("/cache/clear", apiController.ClearCache)
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "media-service",
		})
	})

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Media Service API",
			"endpoints": []string{
				"GET /api/albums",
				"GET /api/album/:hash",
				"GET /api/album-art/:thumbKey",
				"GET /api/play/:hash - Stream audio (supports seeking)",
				"GET /api/stats",
				"POST /api/admin/rescan",
				"GET /api/admin/cache/stats",
				"POST /api/admin/cache/clear",
				"GET /health",
			},
		})
	})
}
