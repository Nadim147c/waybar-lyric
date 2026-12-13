package cache

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
)

// CacheSize is the max amount lyrics to save into the cache.
const CacheSize = 20

// Cache is used to cache lyrics in memory.
type Cache[T any] struct {
	mu    sync.Mutex
	store map[string]T
}

// NewCache creates a new instance of Cachhe.
func NewCache[T any]() *Cache[T] {
	c := new(Cache[T])
	c.store = make(map[string]T, CacheSize)
	return c
}

// NotFound saves a empty lyrics to Cache.
func (s *Cache[T]) NotFound(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.store) == CacheSize {
		clear(s.store) // clear in memory cache
	}

	var v T
	s.store[id] = v
}

// Save saves lyrics to Cache.
func (s *Cache[T]) Save(key string, lyrics T) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.store) == CacheSize {
		clear(s.store) // clear in memory cache
	}

	s.store[key] = lyrics
	return s.saveCache(key, lyrics)
}

// Load loads lyrics from Cache.
func (s *Cache[T]) Load(id string, diskCache bool) (v T, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if v, ok := s.store[id]; ok {
		return v, nil
	}

	if !diskCache {
		return v, os.ErrNotExist
	}

	lyrics, err := s.loadCache(id)
	if err != nil {
		return lyrics, err
	}

	if len(s.store) == CacheSize {
		slog.Debug("Flushing memory cache")
		clear(s.store) // clear in memory cache
	}

	s.store[id] = lyrics

	return lyrics, nil
}

func (s *Cache[T]) getCacheDir() (string, error) {
	userCacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("failed to find cache directory: %v", err)
	}

	return filepath.Join(userCacheDir, "waybar-lyric"), nil
}

// CacheExtension is the extension use for cache files.
// .<n>.json.gz; n is the version counter to invalidated old caches.
const CacheExtension = ".10.json.gz"

// SaveCache saves the lyrics to cache.
func (s *Cache[T]) saveCache(id string, lyrics T) error {
	cacheDir, err := s.getCacheDir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(cacheDir, 0o750); err != nil {
		return err
	}

	cachePath := filepath.Join(cacheDir, id+CacheExtension)

	file, err := os.Create(cachePath)
	if err != nil {
		return err
	}
	defer file.Close()

	gz := gzip.NewWriter(file)
	defer gz.Close()

	if err := json.NewEncoder(gz).Encode(&lyrics); err != nil {
		return err
	}

	return gz.Flush()
}

// LoadCache loads the lyrics from cache.
func (s *Cache[T]) loadCache(id string) (T, error) {
	var lyrics T

	cacheDir, err := s.getCacheDir()
	if err != nil {
		return lyrics, err
	}

	cachePath := filepath.Join(cacheDir, id+CacheExtension)

	file, err := os.Open(cachePath)
	if err != nil {
		return lyrics, err
	}
	defer file.Close()

	gz, err := gzip.NewReader(file)
	if err != nil {
		return lyrics, err
	}
	defer gz.Close()

	err = json.NewDecoder(gz).Decode(&lyrics)
	return lyrics, err
}
