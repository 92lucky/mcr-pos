package main

import (
	"log"
	"net/http"
	"os"

	"github.com/92lucky/product-service/configs"
	"github.com/92lucky/product-service/internal/cache"
	"github.com/92lucky/product-service/internal/event"
	"github.com/92lucky/product-service/internal/handler"
	"github.com/92lucky/product-service/internal/repository"
	"github.com/92lucky/product-service/internal/routes"
	"github.com/92lucky/product-service/internal/service"
	"github.com/joho/godotenv"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

func main() {
	//load env
	if _,err:=os.Stat(".env"); err == nil {
		_=godotenv.Load()
	}

	//init env
	env := configs.GetEnv()

	db, err := configs.InitDatabase(env.DBProductUrl)
	if err != nil {
		log.Fatal("fail to connect DB", err)
	}
	defer db.Close()


	cache.InitRedis()

	// Test DB connection
	var now string
	err = db.Get(&now, "SELECT NOW()")
	if err != nil {
		log.Fatal("failed test query", err)
	}
	log.Println("Current time DB :", now)

	// Init repo & service
	repo := repository.NewProductRepository(db)
	productService := service.NewProductService(repo)
	productHandler := handler.NewProductHandler(productService)

	// Init routes (HTTP)
	r := mux.NewRouter()
	routes.RegisterProductRoutes(r, productHandler)

	go event.ConsumeOrders("order_queue", productService.ProcessOrderFromQueue)


	// Run HTTP server
	log.Println("Product service running at :7002")
	log.Fatal(http.ListenAndServe(":7002", r))
}
