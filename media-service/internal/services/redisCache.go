package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"media-service/internal/models"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisCache(host, port, password string, db int) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: password,
		DB:       db,
	})

	ctx := context.Background()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %v", err)
	}

	fmt.Println("Connected to Redis successfully")

	return &RedisCache{
		client: client,
		ctx:    ctx,
	}, nil
}

func (r *RedisCache) SetAlbumArt(albumHash string, imageData []byte) error {
	key := fmt.Sprintf("thumb_%s", albumHash)

	err := r.client.Set(r.ctx, key, imageData, 30*24*time.Hour).Err()
	if err != nil {
		return fmt.Errorf("failed to store album art: %v", err)
	}

	fmt.Printf("Cached album art for hash: %s (%d bytes)\n", albumHash, len(imageData))
	return nil
}

func (r *RedisCache) GetAlbumArt(albumHash string) ([]byte, error) {
	key := fmt.Sprintf("thumb_%s", albumHash)

	imageData, err := r.client.Get(r.ctx, key).Bytes()
	if err == redis.Nil {
		return nil, fmt.Errorf("album art not found for hash: %s", albumHash)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve album art: %v", err)
	}

	return imageData, nil
}

func (r *RedisCache) SetAlbumMetadata(album *models.Album) error {
	key := fmt.Sprintf("album:%s", album.Hash)

	data, err := json.Marshal(album)
	if err != nil {
		return fmt.Errorf("failed to marshal album metadata: %v", err)
	}

	err = r.client.Set(r.ctx, key, data, 7*24*time.Hour).Err()
	if err != nil {
		return fmt.Errorf("failed to store album metadata: %v", err)
	}

	return nil
}

func (r *RedisCache) GetAlbumMetadata(albumHash string) (*models.Album, error) {
	key := fmt.Sprintf("album:%s", albumHash)

	data, err := r.client.Get(r.ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve album metadata: %v", err)
	}

	var album models.Album
	if err := json.Unmarshal(data, &album); err != nil {
		return nil, fmt.Errorf("failed to unmarshal album metadata: %v", err)
	}

	return &album, nil
}

func (r *RedisCache) SetAlbumsList(summaries []models.AlbumSummary) error {
	key := "albums:list"

	data, err := json.Marshal(summaries)
	if err != nil {
		return fmt.Errorf("failed to marshal albums list: %v", err)
	}

	err = r.client.Set(r.ctx, key, data, 7*24*time.Hour).Err()
	if err != nil {
		return fmt.Errorf("failed to store albums list: %v", err)
	}

	return nil
}

func (r *RedisCache) GetAlbumsList() ([]models.AlbumSummary, error) {
	key := "albums:list"

	data, err := r.client.Get(r.ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve albums list: %v", err)
	}

	var summaries []models.AlbumSummary
	if err := json.Unmarshal(data, &summaries); err != nil {
		return nil, fmt.Errorf("failed to unmarshal albums list: %v", err)
	}

	return summaries, nil
}

func (r *RedisCache) SetLastScanTimestamp() error {
	key := "last_scan_timestamp"
	timestamp := time.Now().Unix()

	err := r.client.Set(r.ctx, key, timestamp, 0).Err()
	if err != nil {
		return fmt.Errorf("failed to store last scan timestamp: %v", err)
	}

	return nil
}

func (r *RedisCache) GetLastScanTimestamp() (int64, error) {
	key := "last_scan_timestamp"

	timestamp, err := r.client.Get(r.ctx, key).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("failed to retrieve last scan timestamp: %v", err)
	}

	return timestamp, nil
}

func (r *RedisCache) SetMusicDirectoryHash(directoryHash string) error {
	key := "music_directory_hash"

	err := r.client.Set(r.ctx, key, directoryHash, 0).Err()
	if err != nil {
		return fmt.Errorf("failed to store music directory hash: %v", err)
	}

	return nil
}

func (r *RedisCache) GetMusicDirectoryHash() (string, error) {
	key := "music_directory_hash"

	hash, err := r.client.Get(r.ctx, key).Result()
	if err == redis.Nil {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to retrieve music directory hash: %v", err)
	}

	return hash, nil
}

func (r *RedisCache) DeleteAlbumArt(albumHash string) error {
	key := fmt.Sprintf("thumb_%s", albumHash)

	err := r.client.Del(r.ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to delete album art: %v", err)
	}

	return nil
}

func (r *RedisCache) GetCacheStats() (map[string]interface{}, error) {
	thumbPattern := "thumb_*"
	thumbCount := 0
	thumbIter := r.client.Scan(r.ctx, 0, thumbPattern, 0).Iterator()
	for thumbIter.Next(r.ctx) {
		thumbCount++
	}

	albumPattern := "album:*"
	albumCount := 0
	albumIter := r.client.Scan(r.ctx, 0, albumPattern, 0).Iterator()
	for albumIter.Next(r.ctx) {
		albumCount++
	}

	lastScan, _ := r.GetLastScanTimestamp()

	return map[string]interface{}{
		"total_thumbnails":    thumbCount,
		"total_albums_cached": albumCount,
		"last_scan_timestamp": lastScan,
		"last_scan_time":      time.Unix(lastScan, 0).Format("2006-01-02 15:04:05"),
	}, nil
}

func (r *RedisCache) SetTrackIndex(trackIndex map[string]string) error {
	key := "track:index"

	data, err := json.Marshal(trackIndex)
	if err != nil {
		return fmt.Errorf("failed to marshal track index: %v", err)
	}

	err = r.client.Set(r.ctx, key, data, 7*24*time.Hour).Err()
	if err != nil {
		return fmt.Errorf("failed to store track index: %v", err)
	}

	fmt.Printf("Cached %d track mappings\n", len(trackIndex))
	return nil
}

func (r *RedisCache) GetTrackIndex() (map[string]string, error) {
	key := "track:index"

	data, err := r.client.Get(r.ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve track index: %v", err)
	}

	var trackIndex map[string]string
	if err := json.Unmarshal(data, &trackIndex); err != nil {
		return nil, fmt.Errorf("failed to unmarshal track index: %v", err)
	}

	return trackIndex, nil
}

func (r *RedisCache) ClearAllCache() error {
	patterns := []string{"album:*", "thumb_*", "albums:list", "last_scan_timestamp", "music_directory_hash", "track:index"}

	for _, pattern := range patterns {
		iter := r.client.Scan(r.ctx, 0, pattern, 0).Iterator()
		for iter.Next(r.ctx) {
			if err := r.client.Del(r.ctx, iter.Val()).Err(); err != nil {
				return fmt.Errorf("failed to delete key %s: %v", iter.Val(), err)
			}
		}
		if err := iter.Err(); err != nil {
			return fmt.Errorf("error during scan: %v", err)
		}
	}

	fmt.Println("Cleared all media service cache from Redis")
	return nil
}
