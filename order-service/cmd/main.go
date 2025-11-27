package main

import (
	"log"
	"net/http"
	"os"

	"github.com/92lucky/order-service/configs"
	"github.com/92lucky/order-service/internal/handler"
	"github.com/92lucky/order-service/internal/repository"
	"github.com/92lucky/order-service/internal/routes"
	"github.com/92lucky/order-service/internal/service"
	"github.com/joho/godotenv"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger" // ➜ TAMBAHKAN

	_ "github.com/92lucky/order-service/docs" // ➜ TAMBAHKAN
	_ "github.com/lib/pq"
)



func main() {

	//load Env
if _,err:=os.Stat(".env"); err == nil {
	_=godotenv.Load()
}

env := configs.GetEnv()
	//Init database
	db, err := configs.InitDatabase(env.DBOrderUrl)
	if err != nil {
		log.Fatal("failed to connect to DB:", err)
	}
	defer db.Close()
	log.Println("db ready to use")

	var now string
	err = db.Get(&now, "SELECT NOW()")
	if err != nil {
		log.Fatal("fail test query", err)
	}
	log.Println("current time db", now)

	// ------------ Dependency Injection ------------
	repo := repository.NewOrderRepository(db)
	service := service.NewOrderService(repo, "http://localhost:7002")
	handler := handler.NewOrderHandler(service)

	// ------------ Router ------------
	r := mux.NewRouter()

	// swagger UI route  ➜ WAJIB DITAMBAH
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// register route service order
	routes.RegisterOrderRoutes(r, handler)

	log.Println("Order service running at :7001")
	log.Fatal(http.ListenAndServe(":7001", r))
}
