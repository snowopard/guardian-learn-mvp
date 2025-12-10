package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/yourcompany/agentic-gateway/internal/database"
	"github.com/yourcompany/agentic-gateway/internal/models"
)

type CacheService struct {
	redisCache *database.RedisCache
}

func NewCacheService(redisCache *database.RedisCache) *CacheService {
	return &CacheService{
		redisCache: redisCache,
	}
}

func (s *CacheService) Get(ctx context.Context, query *models.SafeQuery, userID string) ([]map[string]interface{}, bool) {
	cacheKey := s.generateCacheKey(query, userID)

	var result []map[string]interface{}
	found, err := s.redisCache.Get(ctx, cacheKey, &result)
	if err != nil {
		fmt.Printf("Cache get error: %v\n", err)
		return nil, false
	}

	if found {
		// Update last accessed time
		go s.redisCache.Expire(ctx, cacheKey, 5*time.Minute)
	}

	return result, found
}

func (s *CacheService) Set(ctx context.Context, query *models.SafeQuery, userID string, result []map[string]interface{}, ttl time.Duration) {
	if len(result) == 0 {
		return
	}

	cacheKey := s.generateCacheKey(query, userID)

	if err := s.redisCache.Set(ctx, cacheKey, result, ttl); err != nil {
		fmt.Printf("Cache set error: %v\n", err)
	}
}

func (s *CacheService) Invalidate(ctx context.Context, entity string, userID string) error {
	// Implement cache invalidation logic
	// This would clear all cache entries for a specific entity/user combination
	return nil
}

func (s *CacheService) Clear(ctx context.Context) error {
	return s.redisCache.Clear(ctx)
}

func (s *CacheService) GetStats(ctx context.Context) (map[string]interface{}, error) {
	return s.redisCache.GetStats(ctx)
}

func (s *CacheService) CheckRateLimit(ctx context.Context, userID string, endpoint string, limit int, window time.Duration) (bool, error) {
	key := fmt.Sprintf("ratelimit:%s:%s", userID, endpoint)
	return s.redisCache.CheckRateLimit(ctx, key, limit, window)
}

func (s *CacheService) generateCacheKey(query *models.SafeQuery, userID string) string {
	// Create a unique key based on query and user
	data := fmt.Sprintf("%s:%v:%s", query.SQL, query.Parameters, userID)
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:16])
}

// Query result cache with TTL
type QueryCache struct {
	Result    []map[string]interface{} `json:"result"`
	Timestamp time.Time                `json:"timestamp"`
	ExpiresAt time.Time                `json:"expires_at"`
	Entity    string                   `json:"entity"`
	UserID    string                   `json:"user_id"`
	HitCount  int                      `json:"hit_count"`
}

func (s *CacheService) StoreQueryCache(ctx context.Context, cacheKey string, result []map[string]interface{}, entity, userID string, ttl time.Duration) error {
	cacheEntry := QueryCache{
		Result:    result,
		Timestamp: time.Now(),
		ExpiresAt: time.Now().Add(ttl),
		Entity:    entity,
		UserID:    userID,
		HitCount:  1,
	}

	data, err := json.Marshal(cacheEntry)
	if err != nil {
		return err
	}

	return s.redisCache.Set(ctx, cacheKey, data, ttl)
}

func (s *CacheService) GetQueryCache(ctx context.Context, cacheKey string) (*QueryCache, bool) {
	var cacheEntry QueryCache
	found, err := s.redisCache.Get(ctx, cacheKey, &cacheEntry)
	if err != nil || !found {
		return nil, false
	}

	// Check if expired
	if time.Now().After(cacheEntry.ExpiresAt) {
		s.redisCache.Delete(ctx, cacheKey)
		return nil, false
	}

	// Increment hit count
	cacheEntry.HitCount++
	go s.StoreQueryCache(ctx, cacheKey, cacheEntry.Result, cacheEntry.Entity, cacheEntry.UserID, time.Until(cacheEntry.ExpiresAt))

	return &cacheEntry, true
}
