package controllers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"media-service/internal/services"

	"github.com/gin-gonic/gin"
)

type APIController struct {
	Scanner *services.MusicScanner
}

func NewAPIController(scanner *services.MusicScanner) *APIController {
	return &APIController{
		Scanner: scanner,
	}
}

func (ctrl *APIController) GetAlbums(c *gin.Context) {
	summaries := ctrl.Scanner.GetAlbumSummaries()

	response := struct {
		RequestAlbums struct {
			Albums []interface{} `json:"albums"`
		} `json:"request-albums"`
	}{}

	response.RequestAlbums.Albums = make([]interface{}, len(summaries))
	for i, summary := range summaries {
		response.RequestAlbums.Albums[i] = summary
	}

	c.JSON(http.StatusOK, response)
}

func (ctrl *APIController) GetAlbum(c *gin.Context) {
	hash := c.Param("hash")

	album := ctrl.Scanner.GetAlbumByHash(hash)
	if album == nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Album not found",
			"hash":  hash,
		})
		return
	}

	response := struct {
		RequestAlbum struct {
			Album interface{} `json:"album"`
		} `json:"request-album"`
	}{}

	response.RequestAlbum.Album = album

	c.JSON(http.StatusOK, response)
}

func (ctrl *APIController) GetAlbumArt(c *gin.Context) {
	thumbKey := c.Param("thumbKey")

	if thumbKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Thumbnail key is required",
		})
		return
	}

	imageData, err := ctrl.Scanner.GetAlbumArt(thumbKey)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Album art not found",
			"key":   thumbKey,
		})
		return
	}

	c.Header("Content-Type", "image/jpeg")
	c.Header("Cache-Control", "public, max-age=31536000")

	c.Data(http.StatusOK, "image/jpeg", imageData)
}

func (ctrl *APIController) GetStats(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"total_albums":    ctrl.Scanner.GetAlbumCount(),
		"total_tracks":    ctrl.Scanner.GetTotalTracks(),
		"music_directory": ctrl.Scanner.MusicDirectory,
	})
}

func (ctrl *APIController) StreamTrack(c *gin.Context) {
	trackHash := c.Param("hash")

	trackPath, err := ctrl.Scanner.GetTrackPathByHash(trackHash)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Track not found",
			"hash":  trackHash,
		})
		return
	}

	file, err := os.Open(trackPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to open audio file",
		})
		return
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get file info",
		})
		return
	}

	fileSize := stat.Size()

	rangeHeader := c.GetHeader("Range")

	c.Header("Content-Type", "audio/mpeg")
	c.Header("Accept-Ranges", "bytes")
	c.Header("Cache-Control", "public, max-age=86400")
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", filepath.Base(trackPath)))
	c.Header("Expires", time.Now().Add(time.Hour).UTC().Format(http.TimeFormat))

	if rangeHeader != "" {
		ctrl.handleRangeRequest(c, file, fileSize, rangeHeader)
	} else {

		c.Header("Content-Length", strconv.FormatInt(fileSize, 10))
		http.ServeContent(c.Writer, c.Request, "", stat.ModTime(), file)
	}
}

func (ctrl *APIController) handleRangeRequest(c *gin.Context, file *os.File, fileSize int64, rangeHeader string) {

	ranges := strings.Split(strings.TrimPrefix(rangeHeader, "bytes="), "-")
	if len(ranges) != 2 {
		c.Header("Content-Range", fmt.Sprintf("bytes */%d", fileSize))
		c.Status(http.StatusRequestedRangeNotSatisfiable)
		return
	}

	start, err := strconv.ParseInt(ranges[0], 10, 64)
	if err != nil {
		c.Header("Content-Range", fmt.Sprintf("bytes */%d", fileSize))
		c.Status(http.StatusRequestedRangeNotSatisfiable)
		return
	}

	var end int64
	if ranges[1] == "" {

		end = fileSize - 1
	} else {
		end, err = strconv.ParseInt(ranges[1], 10, 64)
		if err != nil {
			c.Header("Content-Range", fmt.Sprintf("bytes */%d", fileSize))
			c.Status(http.StatusRequestedRangeNotSatisfiable)
			return
		}
	}

	if start < 0 || end >= fileSize || start > end {
		c.Header("Content-Range", fmt.Sprintf("bytes */%d", fileSize))
		c.Status(http.StatusRequestedRangeNotSatisfiable)
		return
	}

	chunkSize := end - start + 1

	c.Header("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, fileSize))
	c.Header("Content-Length", strconv.FormatInt(chunkSize, 10))
	c.Status(http.StatusPartialContent)

	if _, err := file.Seek(start, 0); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to seek in file",
		})
		return
	}

	buffer := make([]byte, 8192)
	bytesRemaining := chunkSize

	for bytesRemaining > 0 {
		readSize := int64(len(buffer))
		if readSize > bytesRemaining {
			readSize = bytesRemaining
		}

		n, err := file.Read(buffer[:readSize])
		if err != nil {
			if err.Error() != "EOF" {
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Failed to read file chunk",
				})
				return
			}
			break
		}

		if n > 0 {
			if _, err := c.Writer.Write(buffer[:n]); err != nil {

				return
			}
			bytesRemaining -= int64(n)

			c.Writer.Flush()
		}
	}
}

func (ctrl *APIController) ForceRescan(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "rescan initiated",
		"message": "Forcing full rescan of music directory",
	})

	go func() {
		if err := ctrl.Scanner.ForceRescan(); err != nil {
			println("Error during force rescan:", err.Error())
		}
	}()
}

func (ctrl *APIController) GetCacheStats(c *gin.Context) {

	if !ctrl.Scanner.IsCacheAvailable() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Redis cache not available",
		})
		return
	}

	redisCache := ctrl.Scanner.GetRedisCache()
	if redisCache == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Redis cache not initialized",
		})
		return
	}

	stats, err := redisCache.GetCacheStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (ctrl *APIController) ClearCache(c *gin.Context) {

	if !ctrl.Scanner.IsCacheAvailable() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Redis cache not available",
		})
		return
	}

	redisCache := ctrl.Scanner.GetRedisCache()
	if redisCache == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "Redis cache not initialized",
		})
		return
	}

	if err := redisCache.ClearAllCache(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Cache cleared successfully",
	})
}
