package api

import (
	"crypto/subtle"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method
		c.Next()
		latency := time.Since(start)
		log.Printf("[%s] %s %s %d %v", method, path, c.ClientIP(), c.Writer.Status(), latency)
	}
}

// RateLimiter implements IP-based rate limiting: 100 requests per minute per IP.
func RateLimiter() gin.HandlerFunc {
	const (
		limitPerMinute = 100
		windowSecs     = 60
	)
	type bucket struct {
		tokens    int
		lastReset int64
		mu        sync.Mutex
	}
	var (
		mu      sync.Map
		cleanup = time.NewTicker(10 * time.Minute)
	)
	go func() {
		for range cleanup.C {
			now := time.Now().Unix()
			mu.Range(func(k, v interface{}) bool {
				b := v.(*bucket)
				b.mu.Lock()
				if now-b.lastReset > windowSecs*2 {
					mu.Delete(k)
				}
				b.mu.Unlock()
				return true
			})
		}
	}()

	return func(c *gin.Context) {
		ip := c.ClientIP()
		bv, _ := mu.LoadOrStore(ip, &bucket{
			tokens:    limitPerMinute,
			lastReset: time.Now().Unix(),
		})
		b := bv.(*bucket)
		b.mu.Lock()
		now := time.Now().Unix()
		if now-b.lastReset >= windowSecs {
			b.tokens = limitPerMinute
			b.lastReset = now
		}
		if b.tokens <= 0 {
			b.mu.Unlock()
			c.Header("Retry-After", "60")
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded, max 100 requests per minute"})
			c.Abort()
			return
		}
		b.tokens--
		b.mu.Unlock()
		c.Next()
	}
}

func APIKeyAuth(apiKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if apiKey == "" {
			c.Next()
			return
		}
		key := c.GetHeader("X-API-Key")
		if subtle.ConstantTimeCompare([]byte(key), []byte(apiKey)) != 1 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid API key"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, X-API-Key")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) > 0 {
			c.JSON(http.StatusInternalServerError, gin.H{"errors": c.Errors.Errors()})
		}
	}
}

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if id == "" {
			id = generateRequestID()
		}
		c.Set("request_id", id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}

func generateRequestID() string {
	return time.Now().Format("20060102150405.000000")
}