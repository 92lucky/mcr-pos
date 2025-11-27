package cache

import (
	"context"
	"log"

	"github.com/92lucky/product-service/configs"
	"github.com/redis/go-redis/v9"
)

var RedisClient *redis.Client
var Ctx = context.Background()

func InitRedis() {
    env := configs.GetEnv()

    RedisClient = redis.NewClient(&redis.Options{
        Addr:     env.RedisHost + ":" + env.RedisPort,
        Password: "",
        DB:       0,
    })

    _, err := RedisClient.Ping(Ctx).Result()
    if err != nil {
        log.Fatalf("Gagal konek Redis: %v", err)
    }
}
