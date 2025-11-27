package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/92lucky/auth-service/configs"
	"github.com/92lucky/auth-service/internal/handler"
	"github.com/92lucky/auth-service/internal/repository"
	"github.com/92lucky/auth-service/internal/router"
	"github.com/92lucky/auth-service/internal/service"
	"github.com/joho/godotenv"
)

func main() {
	// load .env
	if _, err := os.Stat(".env"); err == nil {
		_ = godotenv.Load()
	}
	
	env := configs.GetEnv()

	// init DB
	db, err := configs.InitDatabase(env.DBAuthUrl)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// init logger
	if err := configs.InitLogger(); err != nil {
		log.Fatal(err)
	}
	defer configs.Logger.Sync()

	// init redis
	rdb := configs.NewRedisClient()

	// rate limiter
	limiter := service.NewRateLimiter(rdb, 5, 1*time.Minute)

	// -----------------------
	// init repository & service
	// -----------------------

	// repo konkret (implement UserRepoInterface)
	userRepo := repository.NewUserRepository(db)

	// login blocker konkret (implement LoginBlockerInterface)
	blocker := service.NewLoginBlocker(rdb)

	// service menerima interface, tapi kita kirim struct konkret
	authService := service.NewAuthService(userRepo, blocker)

	// -----------------------
	// init handler & router
	// -----------------------
	authHandler := handler.NewAuthHandler(authService)
	r := router.NewRouter(authHandler, limiter)

	// run server
	log.Println("🚀 Auth service running on :7000")
	if err := http.ListenAndServe(":7000", r); err != nil {
		log.Fatal(err)
	}
}
