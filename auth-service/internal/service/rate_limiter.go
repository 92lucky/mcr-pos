package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

type RateLimiter struct {
	redisClient *redis.Client
	limit       int
	window      time.Duration
}

func NewRateLimiter(redisClient *redis.Client, limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		redisClient: redisClient,
		limit:       limit,
		window:      window,
	}
}

// Middleware HTTP
func (r *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		ctx := req.Context() // pakai context dari request

		// 1. Ambil IP (hapus port)
		ip := strings.Split(req.RemoteAddr, ":")[0]
		ipKey := fmt.Sprintf("rate:ip:%s", ip)

		// 2. Ambil username dari body JSON
		body, _ := io.ReadAll(req.Body)
		req.Body.Close()
		req.Body = io.NopCloser(strings.NewReader(string(body)))

		var loginData map[string]interface{}
		_ = json.Unmarshal(body, &loginData)

		username := ""
		if val, ok := loginData["name"].(string); ok {
			username = val
		}
		userKey := fmt.Sprintf("rate:user:%s", username)

		// 3. Cek limit IP
		if !r.allow(ctx, ipKey) {
			http.Error(w, "Too Many Requests (IP limit)", http.StatusTooManyRequests)
			return
		}

		// 4. Cek limit username
		if username != "" && !r.allow(ctx, userKey) {
			http.Error(w, "Too Many Requests (username limit)", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, req)
	})
}

// Check dan increment limit di Redis
func (r *RateLimiter) allow(ctx context.Context, key string) bool {
	count, err := r.redisClient.Get(ctx, key).Int()
	if err != nil && err != redis.Nil {
		return false
	}

	if count >= r.limit {
		return false
	}

	pipe := r.redisClient.TxPipeline()
	pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, r.window)
	_, _ = pipe.Exec(ctx)

	return true
}
