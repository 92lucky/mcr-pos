package configs

import "os"

type Env struct {
    DBAuthUrl    string
    DBOrderUrl   string
    DBProductUrl string
    SecretJwt    string
    RedisHost    string
    RedisPort    string
}

func GetEnv() *Env {
    host := os.Getenv("REDIS_HOST")
    if host == "" {
        host = "redis"
    }

    port := os.Getenv("REDIS_PORT")
    if port == "" {
        port = "6379"
    }

    return &Env{
        DBAuthUrl:    os.Getenv("DB_AUTH_URL"),
        DBOrderUrl:   os.Getenv("DB_ORDER_URL"),
        DBProductUrl: os.Getenv("DB_PRODUCT_URL"),
        SecretJwt:    os.Getenv("SECRET_JWT_KEY"),
        RedisHost:    host,
        RedisPort:    port,
    }
}
