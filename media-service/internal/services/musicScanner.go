package services

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"media-service/internal/models"

	"github.com/dhowden/tag"
)

type TrackLocation struct {
	Hash      string
	FilePath  string
	AlbumHash string
}

type MusicScanner struct {
	MusicDirectory string
	Albums         map[string]*models.Album
	AlbumArt       map[string][]byte
	TrackIndex     map[string]*TrackLocation
	mu             sync.RWMutex
	redisCache     *RedisCache
	useCache       bool
}

func (ms *MusicScanner) GetRedisCache() *RedisCache {
	return ms.redisCache
}

func (ms *MusicScanner) IsCacheAvailable() bool {
	return ms.useCache && ms.redisCache != nil
}

func NewMusicScanner(musicDir string, redisCache *RedisCache) *MusicScanner {
	return &MusicScanner{
		MusicDirectory: musicDir,
		Albums:         make(map[string]*models.Album),
		AlbumArt:       make(map[string][]byte),
		TrackIndex:     make(map[string]*TrackLocation),
		redisCache:     redisCache,
		useCache:       redisCache != nil,
	}
}

func (ms *MusicScanner) ScanDirectory(forceRescan bool) error {
	fmt.Printf("Scanning music directory: %s\n", ms.MusicDirectory)

	if ms.useCache && !forceRescan {

		if ms.isDirectoryUnchanged() {
			fmt.Println("Music directory unchanged, loading from Redis cache...")
			if err := ms.loadFromCache(); err == nil {
				fmt.Printf("Successfully loaded %d albums from cache\n", len(ms.Albums))
				return nil
			}
			fmt.Println("Failed to load from cache, performing full scan...")
		} else {
			fmt.Println("Music directory changed, performing full scan...")
		}
	}

	if err := ms.performFullScan(); err != nil {
		return err
	}

	if ms.useCache {
		if err := ms.saveToCache(); err != nil {
			fmt.Printf("Warning: Failed to cache scan results: %v\n", err)
		}
	}

	return nil
}

func (ms *MusicScanner) isDirectoryUnchanged() bool {
	currentHash, err := ms.calculateDirectoryHash()
	if err != nil {
		fmt.Printf("Warning: Failed to calculate directory hash: %v\n", err)
		return false
	}

	storedHash, err := ms.redisCache.GetMusicDirectoryHash()
	if err != nil {
		return false
	}

	if storedHash == "" {
		return false
	}

	return currentHash == storedHash
}

func (ms *MusicScanner) calculateDirectoryHash() (string, error) {
	hash := md5.New()

	err := filepath.Walk(ms.MusicDirectory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, _ := filepath.Rel(ms.MusicDirectory, path)
		hash.Write([]byte(relPath))
		hash.Write([]byte(info.ModTime().String()))
		hash.Write([]byte(strconv.FormatInt(info.Size(), 10)))

		return nil
	})

	if err != nil {
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

func (ms *MusicScanner) isAudioFile(ext string) bool {
	supportedFormats := []string{".mp3", ".flac", ".m4a", ".ogg", ".wav", ".m4b", ".m4p"}
	for _, format := range supportedFormats {
		if ext == format {
			return true
		}
	}
	return false
}

func (ms *MusicScanner) getTrackDuration(filePath string) int {

	cmd := exec.Command("ffprobe",
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		filePath,
	)

	output, err := cmd.Output()
	if err != nil {
		fmt.Printf("Warning: Failed to get duration for %s: %v\n", filePath, err)
		return ms.getDurationFallback(filePath)
	}

	durationStr := strings.TrimSpace(string(output))
	durationFloat, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		fmt.Printf("Warning: Failed to parse duration for %s: %v\n", filePath, err)
		return ms.getDurationFallback(filePath)
	}

	durationSeconds := int(durationFloat)

	if durationSeconds >= 30 && durationSeconds <= 3600 {
		return durationSeconds
	}

	return ms.getDurationFallback(filePath)
}

func (ms *MusicScanner) getDurationFallback(filePath string) int {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return 180
	}

	fileSize := fileInfo.Size()
	if fileSize > 0 {

		estimatedSeconds := int(fileSize / 16000)
		if estimatedSeconds > 0 && estimatedSeconds < 3600 {
			return estimatedSeconds
		}
	}

	return 180
}

func (ms *MusicScanner) getAlbumKey(metadata tag.Metadata) string {
	albumName := models.NormalizeString(metadata.Album())
	artist := models.NormalizeString(metadata.Artist())
	return fmt.Sprintf("%s|%s", albumName, artist)
}

func (ms *MusicScanner) getOrCreateAlbum(key string, metadata tag.Metadata) *models.Album {
	ms.mu.RLock()
	album, exists := ms.Albums[key]
	ms.mu.RUnlock()

	if exists {
		return album
	}

	newAlbum := &models.Album{
		Name:              models.NormalizeString(metadata.Album()),
		Artist:            models.NormalizeString(metadata.Artist()),
		Year:              metadata.Year(),
		Genre:             models.NormalizeString(metadata.Genre()),
		Duration:          "0:00",
		TrackCount:        0,
		AlbumArtThumbnail: "",
		Tracks:            []models.Track{},
	}

	ms.mu.Lock()
	ms.Albums[key] = newAlbum
	ms.mu.Unlock()

	return newAlbum
}

func (ms *MusicScanner) calculateAlbumDurations() {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	for _, album := range ms.Albums {
		totalSeconds := 0
		for _, track := range album.Tracks {
			totalSeconds += models.ParseDurationToSeconds(track.Duration)
		}
		album.Duration = models.FormatDuration(totalSeconds)
	}
}

func (ms *MusicScanner) cacheAllAlbumArt() error {
	if ms.redisCache == nil {
		return fmt.Errorf("redis cache not initialized")
	}

	ms.mu.RLock()
	defer ms.mu.RUnlock()

	successCount := 0
	for albumHash, artData := range ms.AlbumArt {

		jpegData, err := ms.convertToJPEG(artData)
		if err != nil {
			fmt.Printf("Warning: Failed to convert album art to JPEG for hash %s: %v\n", albumHash, err)
			continue
		}

		if err := ms.redisCache.SetAlbumArt(albumHash, jpegData); err != nil {
			fmt.Printf("Warning: Failed to cache album art for hash %s: %v\n", albumHash, err)
			continue
		}
		successCount++
	}

	fmt.Printf("Cached %d album art images in Redis\n", successCount)
	return nil
}

func (ms *MusicScanner) convertToJPEG(imageData []byte) ([]byte, error) {

	img, _, err := image.Decode(bytes.NewReader(imageData))
	if err != nil {

		if len(imageData) > 2 && imageData[0] == 0xFF && imageData[1] == 0xD8 {
			return imageData, nil
		}
		return nil, fmt.Errorf("failed to decode image: %v", err)
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		return nil, fmt.Errorf("failed to encode as JPEG: %v", err)
	}

	return buf.Bytes(), nil
}

func (ms *MusicScanner) GetAlbumSummaries() []models.AlbumSummary {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	summaries := make([]models.AlbumSummary, 0, len(ms.Albums))

	for _, album := range ms.Albums {
		summary := models.AlbumSummary{
			Name:              album.Name,
			Artist:            album.Artist,
			AlbumArtThumbnail: album.AlbumArtThumbnail,
			Hash:              album.Hash,
		}
		summaries = append(summaries, summary)
	}

	return summaries
}

func (ms *MusicScanner) GetAlbumByHash(hash string) *models.Album {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	for _, album := range ms.Albums {
		if album.Hash == hash {

			albumCopy := *album
			albumCopy.Tracks = make([]models.Track, len(album.Tracks))
			copy(albumCopy.Tracks, album.Tracks)
			return &albumCopy
		}
	}
	return nil
}

func (ms *MusicScanner) GetAlbumArt(thumbKey string) ([]byte, error) {
	if ms.redisCache == nil {
		return nil, fmt.Errorf("redis cache not initialized")
	}

	albumHash := strings.TrimPrefix(thumbKey, "thumb_")
	if albumHash == thumbKey {
		return nil, fmt.Errorf("invalid thumbnail key format: %s", thumbKey)
	}

	return ms.redisCache.GetAlbumArt(albumHash)
}

func (ms *MusicScanner) GetAlbumCount() int {
	ms.mu.RLock()
	defer ms.mu.RUnlock()
	return len(ms.Albums)
}

func (ms *MusicScanner) GetTotalTracks() int {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	total := 0
	for _, album := range ms.Albums {
		total += len(album.Tracks)
	}
	return total
}

func (ms *MusicScanner) ForceRescan() error {

	ms.mu.Lock()
	ms.Albums = make(map[string]*models.Album)
	ms.AlbumArt = make(map[string][]byte)
	ms.TrackIndex = make(map[string]*TrackLocation)
	ms.mu.Unlock()

	if ms.useCache {
		if err := ms.redisCache.ClearAllCache(); err != nil {
			fmt.Printf("Warning: Failed to clear Redis cache: %v\n", err)
		}
	}

	return ms.ScanDirectory(true)
}

func (ms *MusicScanner) processAudioFile(filePath string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	metadata, err := tag.ReadFrom(file)
	if err != nil {
		return fmt.Errorf("failed to read metadata: %v", err)
	}

	trackNum, _ := metadata.Track()
	discNum, _ := metadata.Disc()

	durationSeconds := ms.getTrackDuration(filePath)

	track := models.Track{
		Title:               models.NormalizeString(metadata.Title()),
		ContributingArtists: models.NormalizeString(metadata.Artist()),
		Duration:            models.FormatDuration(durationSeconds),
		TrackNumber:         trackNum,
		DiscNumber:          discNum,
		Hash:                "",
		FilePath:            filePath,
	}

	albumKey := ms.getAlbumKey(metadata)
	album := ms.getOrCreateAlbum(albumKey, metadata)

	if picture := metadata.Picture(); picture != nil {
		ms.mu.Lock()

		ms.AlbumArt["pending_"+albumKey] = picture.Data
		ms.mu.Unlock()
	}

	ms.mu.Lock()
	album.Tracks = append(album.Tracks, track)
	album.TrackCount = len(album.Tracks)
	ms.mu.Unlock()

	return nil
}

func (ms *MusicScanner) calculateAllHashes() {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	for _, album := range ms.Albums {
		for i := range album.Tracks {

			album.Tracks[i].Hash = models.CalculateTrackHash(album.Tracks[i])

			if album.Tracks[i].FilePath != "" {
				ms.TrackIndex[album.Tracks[i].Hash] = &TrackLocation{
					Hash:      album.Tracks[i].Hash,
					FilePath:  album.Tracks[i].FilePath,
					AlbumHash: "",
				}
			}
		}

		album.Hash = models.CalculateAlbumHash(*album)

		album.AlbumArtThumbnail = models.GenerateThumbnailKey(album.Hash)

		for i := range album.Tracks {
			if location, exists := ms.TrackIndex[album.Tracks[i].Hash]; exists {
				location.AlbumHash = album.Hash
			}
		}
	}

	for tempKey, artData := range ms.AlbumArt {
		if strings.HasPrefix(tempKey, "pending_") {

			albumKey := strings.TrimPrefix(tempKey, "pending_")
			if album, exists := ms.Albums[albumKey]; exists && album.Hash != "" {
				ms.AlbumArt[album.Hash] = artData
				delete(ms.AlbumArt, tempKey)
			}
		}
	}

	fmt.Printf("Calculated hashes and indexed %d tracks\n", len(ms.TrackIndex))
}

func (ms *MusicScanner) indexTracks() {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	ms.TrackIndex = make(map[string]*TrackLocation)

	filepath.Walk(ms.MusicDirectory, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if !ms.isAudioFile(ext) {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		metadata, err := tag.ReadFrom(file)
		if err != nil {
			return nil
		}

		durationSeconds := ms.getTrackDuration(path)
		tempTrack := models.Track{
			Title:               models.NormalizeString(metadata.Title()),
			ContributingArtists: models.NormalizeString(metadata.Artist()),
			Duration:            models.FormatDuration(durationSeconds),
			TrackNumber:         func() int { tn, _ := metadata.Track(); return tn }(),
			DiscNumber:          func() int { dn, _ := metadata.Disc(); return dn }(),
		}
		trackHash := models.CalculateTrackHash(tempTrack)

		for _, album := range ms.Albums {
			for _, track := range album.Tracks {
				if track.Hash == trackHash {
					ms.TrackIndex[trackHash] = &TrackLocation{
						Hash:      trackHash,
						FilePath:  path,
						AlbumHash: album.Hash,
					}

					break
				}
			}
		}

		return nil
	})

	fmt.Printf("Indexed %d tracks with file paths\n", len(ms.TrackIndex))
}

func (ms *MusicScanner) performFullScan() error {

	if _, err := os.Stat(ms.MusicDirectory); os.IsNotExist(err) {
		return fmt.Errorf("music directory does not exist: %s", ms.MusicDirectory)
	}

	startTime := time.Now()

	err := filepath.Walk(ms.MusicDirectory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if ms.isAudioFile(ext) {
			if err := ms.processAudioFile(path); err != nil {
				fmt.Printf("Warning: Error processing file %s: %v\n", path, err)

			}
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("error scanning directory: %v", err)
	}

	ms.calculateAlbumDurations()
	ms.calculateAllHashes()

	ms.indexTracks()

	if ms.useCache {
		if err := ms.cacheAllAlbumArt(); err != nil {
			fmt.Printf("Warning: Failed to cache album art: %v\n", err)
		}
	}

	elapsed := time.Since(startTime)
	fmt.Printf("Full scan completed in %s. Found %d albums, %d tracks\n",
		elapsed, len(ms.Albums), len(ms.TrackIndex))
	return nil
}

func (ms *MusicScanner) resolveTrackPaths() {
	fmt.Println("Resolving track file paths from cache...")

	ms.mu.RLock()
	tracksToResolve := make([]*TrackLocation, 0)
	for _, location := range ms.TrackIndex {
		if location.FilePath == "" {
			tracksToResolve = append(tracksToResolve, location)
		}
	}
	ms.mu.RUnlock()

	if len(tracksToResolve) == 0 {
		fmt.Println("All track paths already resolved")
		return
	}

	fmt.Printf("Resolving %d track paths...\n", len(tracksToResolve))

	filepath.Walk(ms.MusicDirectory, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if !ms.isAudioFile(ext) {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		metadata, err := tag.ReadFrom(file)
		if err != nil {
			return nil
		}

		durationSeconds := ms.getTrackDuration(path)
		tempTrack := models.Track{
			Title:               models.NormalizeString(metadata.Title()),
			ContributingArtists: models.NormalizeString(metadata.Artist()),
			Duration:            models.FormatDuration(durationSeconds),
			TrackNumber:         func() int { tn, _ := metadata.Track(); return tn }(),
			DiscNumber:          func() int { dn, _ := metadata.Disc(); return dn }(),
		}
		trackHash := models.CalculateTrackHash(tempTrack)

		ms.mu.Lock()
		if location, exists := ms.TrackIndex[trackHash]; exists && location.FilePath == "" {
			location.FilePath = path
			fmt.Printf("Resolved track path: %s -> %s\n", trackHash[:16], path)
		}
		ms.mu.Unlock()

		return nil
	})

	ms.mu.RLock()
	unresolved := 0
	for _, location := range ms.TrackIndex {
		if location.FilePath == "" {
			unresolved++
		}
	}
	ms.mu.RUnlock()

	if unresolved > 0 {
		fmt.Printf("Warning: %d tracks could not be resolved\n", unresolved)
	} else {
		fmt.Println("All track paths resolved successfully")
	}
}

func (ms *MusicScanner) saveToCache() error {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	summaries := make([]models.AlbumSummary, 0, len(ms.Albums))
	for _, album := range ms.Albums {
		summary := models.AlbumSummary{
			Name:              album.Name,
			Artist:            album.Artist,
			AlbumArtThumbnail: album.AlbumArtThumbnail,
			Hash:              album.Hash,
		}
		summaries = append(summaries, summary)
	}

	if err := ms.redisCache.SetAlbumsList(summaries); err != nil {
		return err
	}

	for _, album := range ms.Albums {
		if err := ms.redisCache.SetAlbumMetadata(album); err != nil {
			fmt.Printf("Warning: Failed to cache album %s: %v\n", album.Hash, err)
		}
	}

	trackMapping := make(map[string]string)
	for hash, location := range ms.TrackIndex {
		trackMapping[hash] = location.FilePath
	}

	if err := ms.redisCache.SetTrackIndex(trackMapping); err != nil {
		fmt.Printf("Warning: Failed to cache track index: %v\n", err)
	}

	dirHash, err := ms.calculateDirectoryHash()
	if err == nil {
		ms.redisCache.SetMusicDirectoryHash(dirHash)
	}

	ms.redisCache.SetLastScanTimestamp()

	fmt.Printf("Cached %d albums and %d tracks to Redis\n", len(ms.Albums), len(trackMapping))
	return nil
}

func (ms *MusicScanner) loadFromCache() error {

	summaries, err := ms.redisCache.GetAlbumsList()
	if err != nil {
		return err
	}

	if summaries == nil {
		return fmt.Errorf("no cached albums list found")
	}

	trackMapping, err := ms.redisCache.GetTrackIndex()
	if err != nil {
		fmt.Printf("Warning: Failed to load track index: %v\n", err)
		trackMapping = make(map[string]string)
	}

	ms.mu.Lock()
	defer ms.mu.Unlock()

	for _, summary := range summaries {
		album, err := ms.redisCache.GetAlbumMetadata(summary.Hash)
		if err != nil {
			fmt.Printf("Warning: Failed to load album %s: %v\n", summary.Hash, err)
			continue
		}

		if album != nil {

			albumKey := fmt.Sprintf("%s|%s", album.Name, album.Artist)
			ms.Albums[albumKey] = album
		}
	}

	for trackHash, filePath := range trackMapping {

		if _, err := os.Stat(filePath); err == nil {
			ms.TrackIndex[trackHash] = &TrackLocation{
				Hash:      trackHash,
				FilePath:  filePath,
				AlbumHash: "",
			}
		} else {
			fmt.Printf("Warning: Track file no longer exists: %s\n", filePath)
		}
	}

	for _, album := range ms.Albums {
		for _, track := range album.Tracks {
			if location, exists := ms.TrackIndex[track.Hash]; exists {
				location.AlbumHash = album.Hash
			}
		}
	}

	if len(ms.Albums) == 0 {
		return fmt.Errorf("no albums loaded from cache")
	}

	fmt.Printf("Loaded %d albums and %d track mappings from cache\n",
		len(ms.Albums), len(ms.TrackIndex))

	return nil
}

func (ms *MusicScanner) GetTrackPathByHash(trackHash string) (string, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	location, exists := ms.TrackIndex[trackHash]
	if !exists {
		return "", fmt.Errorf("track not found with hash: %s", trackHash)
	}

	if location.FilePath == "" {

		ms.mu.RUnlock()
		ms.resolveSingleTrack(trackHash, location)
		ms.mu.RLock()

		if location.FilePath == "" {
			return "", fmt.Errorf("track file not found for hash: %s", trackHash)
		}
	}

	if _, err := os.Stat(location.FilePath); os.IsNotExist(err) {
		return "", fmt.Errorf("track file no longer exists: %s", location.FilePath)
	}

	return location.FilePath, nil
}

func (ms *MusicScanner) resolveSingleTrack(trackHash string, location *TrackLocation) {
	fmt.Printf("Attempting to resolve track path for hash: %s\n", trackHash)

	filepath.Walk(ms.MusicDirectory, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		ext := strings.ToLower(filepath.Ext(path))
		if !ms.isAudioFile(ext) {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer file.Close()

		metadata, err := tag.ReadFrom(file)
		if err != nil {
			return nil
		}

		durationSeconds := ms.getTrackDuration(path)
		tempTrack := models.Track{
			Title:               models.NormalizeString(metadata.Title()),
			ContributingArtists: models.NormalizeString(metadata.Artist()),
			Duration:            models.FormatDuration(durationSeconds),
			TrackNumber:         func() int { tn, _ := metadata.Track(); return tn }(),
			DiscNumber:          func() int { dn, _ := metadata.Disc(); return dn }(),
		}
		calculatedHash := models.CalculateTrackHash(tempTrack)

		if calculatedHash == trackHash {
			ms.mu.Lock()
			location.FilePath = path
			ms.mu.Unlock()
			fmt.Printf("Resolved track path: %s -> %s\n", trackHash[:16], path)
			return filepath.SkipAll
		}

		return nil
	})
}
