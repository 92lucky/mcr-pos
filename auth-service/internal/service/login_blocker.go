package service

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type LoginBlocker struct {
	Redis  *redis.Client
	MaxTry int
	Block  time.Duration
}

func NewLoginBlocker(rdb *redis.Client) *LoginBlocker {
	return &LoginBlocker{
		Redis:  rdb,
		MaxTry: 5,
		Block:  5 * time.Minute,
	}
}

// Cek apakah user diblokir
func (b *LoginBlocker) IsBlocked(ctx context.Context, username string) bool {
	key := fmt.Sprintf("block:%s", username)
	exists, _ := b.Redis.Exists(ctx, key).Result()
	return exists == 1
}

// Tambah hitungan gagal login
func (b *LoginBlocker) AddFail(ctx context.Context, username string) {
	failKey := fmt.Sprintf("fail:%s", username)
	count, _ := b.Redis.Incr(ctx, failKey).Result()

	// Set expired agar reset otomatis
	b.Redis.Expire(ctx, failKey, b.Block)

	// Jika sudah MaxTry → block user
	if count >= int64(b.MaxTry) {
		blockKey := fmt.Sprintf("block:%s", username)
		b.Redis.Set(ctx, blockKey, "1", b.Block)
	}
}

// Reset hitungan jika login sukses
func (b *LoginBlocker) Reset(ctx context.Context, username string) {
	failKey := fmt.Sprintf("fail:%s", username)
	b.Redis.Del(ctx, failKey)
}
