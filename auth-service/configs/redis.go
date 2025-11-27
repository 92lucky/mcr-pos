package configs

import (
	"github.com/redis/go-redis/v9"
)

func NewRedisClient() *redis.Client {
	env := GetEnv()

	return redis.NewClient(&redis.Options{
		Addr:     env.RedisHost + ":" + env.RedisPort,
		
		
	})
}
