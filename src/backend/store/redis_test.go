package store

import (
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func setupTestRedis(t *testing.T) (*RedisStore, *miniredis.Miniredis) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	store := &RedisStore{
		client:     client,
		maxRetries: 3,
		enableLog:  false,
	}

	return store, mr
}

func TestRedisStore_GetCachedRule(t *testing.T) {
	store, mr := setupTestRedis(t)
	defer store.Close()
	defer mr.Close()

	// Test cache miss
	val, err := store.GetCachedRule("nonexistent")
	if err != nil {
		t.Errorf("GetCachedRule(nonexistent) error = %v", err)
	}
	if val != "" {
		t.Errorf("GetCachedRule(nonexistent) = %v, want empty string", val)
	}

	// Test cache hit
	err = store.SetCachedRule("test-key", "test-value", 10*time.Second)
	if err != nil {
		t.Errorf("SetCachedRule error = %v", err)
	}

	val, err = store.GetCachedRule("test-key")
	if err != nil {
		t.Errorf("GetCachedRule(test-key) error = %v", err)
	}
	if val != "test-value" {
		t.Errorf("GetCachedRule(test-key) = %v, want test-value", val)
	}
}

func TestRedisStore_SetCachedRule(t *testing.T) {
	store, mr := setupTestRedis(t)
	defer store.Close()
	defer mr.Close()

	err := store.SetCachedRule("key1", "value1", time.Hour)
	if err != nil {
		t.Errorf("SetCachedRule error = %v", err)
	}

	val, _ := store.GetCachedRule("key1")
	if val != "value1" {
		t.Errorf("SetCachedRule: expected value1, got %v", val)
	}

	// Verify TTL
	if !mr.Exists("rule:key1") {
		t.Errorf("SetCachedRule: key not found in miniredis")
	}
}

func TestRedisStore_InvalidateRuleCache(t *testing.T) {
	store, mr := setupTestRedis(t)
	defer store.Close()
	defer mr.Close()

	err := store.SetCachedRule("to-delete", "value", time.Hour)
	if err != nil {
		t.Errorf("SetCachedRule error = %v", err)
	}

	err = store.InvalidateRuleCache("to-delete")
	if err != nil {
		t.Errorf("InvalidateRuleCache error = %v", err)
	}

	val, _ := store.GetCachedRule("to-delete")
	if val != "" {
		t.Errorf("InvalidateRuleCache: key still exists, got %v", val)
	}
}

func TestRedisStore_GetBulkCachedRules(t *testing.T) {
	store, mr := setupTestRedis(t)
	defer store.Close()
	defer mr.Close()

	// Set up some cached rules
	rules := map[string]string{
		"bulk-key-1": "value1",
		"bulk-key-2": "value2",
		"bulk-key-3": "value3",
	}
	err := store.SetBulkCachedRules(rules, time.Hour)
	if err != nil {
		t.Errorf("SetBulkCachedRules error = %v", err)
	}

	// Test bulk retrieval
	keys := []string{"bulk-key-1", "bulk-key-2", "bulk-key-3", "nonexistent"}
	result, err := store.GetBulkCachedRules(keys)
	if err != nil {
		t.Errorf("GetBulkCachedRules error = %v", err)
	}

	if len(result) != 3 {
		t.Errorf("GetBulkCachedRules: expected 3 results, got %d", len(result))
	}

	if result["bulk-key-1"] != "value1" {
		t.Errorf("GetBulkCachedRules: bulk-key-1 = %v, want value1", result["bulk-key-1"])
	}
	if result["bulk-key-2"] != "value2" {
		t.Errorf("GetBulkCachedRules: bulk-key-2 = %v, want value2", result["bulk-key-2"])
	}
	if result["bulk-key-3"] != "value3" {
		t.Errorf("GetBulkCachedRules: bulk-key-3 = %v, want value3", result["bulk-key-3"])
	}
	if _, exists := result["nonexistent"]; exists {
		t.Errorf("GetBulkCachedRules: nonexistent key should not be in result")
	}
}

func TestRedisStore_SetBulkCachedRules(t *testing.T) {
	store, mr := setupTestRedis(t)
	defer store.Close()
	defer mr.Close()

	rules := map[string]string{
		"bulk1": "val1",
		"bulk2": "val2",
	}
	err := store.SetBulkCachedRules(rules, time.Hour)
	if err != nil {
		t.Errorf("SetBulkCachedRules error = %v", err)
	}

	// Verify all keys exist
	for key := range rules {
		if !mr.Exists("rule:" + key) {
			t.Errorf("SetBulkCachedRules: key %s not found", key)
		}
	}
}

func TestRedisStore_InvalidateBulkCache(t *testing.T) {
	store, mr := setupTestRedis(t)
	defer store.Close()
	defer mr.Close()

	// Set up some cached rules
	rules := map[string]string{
		"del-key-1": "value1",
		"del-key-2": "value2",
	}
	store.SetBulkCachedRules(rules, time.Hour)

	err := store.InvalidateBulkCache([]string{"del-key-1", "del-key-2"})
	if err != nil {
		t.Errorf("InvalidateBulkCache error = %v", err)
	}

	result, _ := store.GetBulkCachedRules([]string{"del-key-1", "del-key-2"})
	if len(result) != 0 {
		t.Errorf("InvalidateBulkCache: keys still exist in cache")
	}
}

func TestRedisStore_GetCacheStats(t *testing.T) {
	store, mr := setupTestRedis(t)
	defer store.Close()
	defer mr.Close()

	// Generate some hits and misses
	store.SetCachedRule("key1", "val1", time.Hour)
	store.GetCachedRule("key1")        // hit
	store.GetCachedRule("nonexistent") // miss
	store.GetCachedRule("nonexistent2") // miss

	hits, misses, hitRate := store.GetCacheStats()
	if hits != 1 {
		t.Errorf("GetCacheStats: hits = %d, want 1", hits)
	}
	if misses != 2 {
		t.Errorf("GetCacheStats: misses = %d, want 2", misses)
	}
	if hitRate < 33.0 || hitRate > 34.0 {
		t.Errorf("GetCacheStats: hitRate = %.2f, want ~33.33", hitRate)
	}
}

func TestRedisStore_IsAvailable(t *testing.T) {
	store, mr := setupTestRedis(t)
	defer mr.Close()

	// When miniredis is running, should be available
	if !store.IsAvailable() {
		t.Errorf("IsAvailable: expected true when miniredis is running")
	}

	// Close miniredis to simulate unavailability
	mr.Close()

	if store.IsAvailable() {
		t.Errorf("IsAvailable: expected false when miniredis is closed")
	}
}

func TestRedisStore_Ping(t *testing.T) {
	store, mr := setupTestRedis(t)
	defer mr.Close()

	err := store.Ping()
	if err != nil {
		t.Errorf("Ping error = %v", err)
	}
}

func TestRedisStore_EmptyBulkKeys(t *testing.T) {
	store, mr := setupTestRedis(t)
	defer store.Close()
	defer mr.Close()

	result, err := store.GetBulkCachedRules([]string{})
	if err != nil {
		t.Errorf("GetBulkCachedRules([]) error = %v", err)
	}
	if len(result) != 0 {
		t.Errorf("GetBulkCachedRules([]) = %v, want empty map", result)
	}

	err = store.SetBulkCachedRules(map[string]string{}, time.Hour)
	if err != nil {
		t.Errorf("SetBulkCachedRules({}) error = %v", err)
	}

	err = store.InvalidateBulkCache([]string{})
	if err != nil {
		t.Errorf("InvalidateBulkCache([]) error = %v", err)
	}
}