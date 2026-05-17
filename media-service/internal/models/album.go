package models

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
	_ "time"
)

type AlbumSummary struct {
	Name              string `json:"name"`
	Artist            string `json:"artist"`
	AlbumArtThumbnail string `json:"album-art-thumbnail"`
	Hash              string `json:"hash"`
}

type Track struct {
	Title               string `json:"title"`
	ContributingArtists string `json:"contributing-artists"`
	Duration            string `json:"duration"`
	TrackNumber         int    `json:"track-number"`
	DiscNumber          int    `json:"disc-number"`
	Hash                string `json:"hash"`
	FilePath            string `json:"-"`
}
type Album struct {
	Name              string  `json:"name"`
	Artist            string  `json:"artist"`
	Year              int     `json:"year"`
	Genre             string  `json:"genre"`
	Duration          string  `json:"duration"`
	TrackCount        int     `json:"track-count"`
	AlbumArtThumbnail string  `json:"album-art-thumbnail"`
	Hash              string  `json:"hash"`
	Tracks            []Track `json:"tracks"`
}

func CalculateTrackHash(track Track) string {
	data := fmt.Sprintf("%s|%s|%s|%d|%d",
		track.Title,
		track.ContributingArtists,
		track.Duration,
		track.TrackNumber,
		track.DiscNumber)
	hash := sha256.Sum256([]byte(data))
	return fmt.Sprintf("%x", hash)
}

func CalculateAlbumHash(album Album) string {
	data := fmt.Sprintf("%s|%s|%d|%s|%s|%d",
		album.Name,
		album.Artist,
		album.Year,
		album.Genre,
		album.Duration,
		album.TrackCount)
	hash := sha256.Sum256([]byte(data))
	return fmt.Sprintf("%x", hash)
}

func NormalizeString(s string) string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return "Unknown"
	}
	return trimmed
}

func FormatDuration(seconds int) string {
	minutes := seconds / 60
	remainingSeconds := seconds % 60
	return fmt.Sprintf("%d:%02d", minutes, remainingSeconds)
}

func ParseDurationToSeconds(duration string) int {
	parts := strings.Split(duration, ":")
	if len(parts) != 2 {
		return 0
	}
	minutes := 0
	seconds := 0
	fmt.Sscanf(parts[0], "%d", &minutes)
	fmt.Sscanf(parts[1], "%d", &seconds)
	return minutes*60 + seconds
}

func SanitizeRedisKey(key string) string {
	reg := regexp.MustCompile(`[^a-zA-Z0-9_:]`)
	sanitized := reg.ReplaceAllString(key, "")

	if sanitized == "" {
		sanitized = "default"
	}

	return sanitized
}

func GenerateThumbnailKey(albumHash string) string {
	return fmt.Sprintf("thumb_%s", albumHash)
}
