package configs

import (
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
)


func InitDatabase(dsn string) (*sqlx.DB,error) {
	if dsn == "" {
return nil,fmt.Errorf("missing DB_URL_PRODUCT ENV")
	}

	db, err := sqlx.Open("postgres",dsn)
	if err != nil {
		return nil, err
	}

	if err:= db.Ping(); err != nil {
		return nil,err
	}

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	log.Println("db success")
	return db,nil
}