package configs

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)


func InitDatabase(dsn string) (*sql.DB,error) {
	if dsn == "" {
        return nil, fmt.Errorf("missing DB_AUTH_URL ENV")
    }
	db, err := sql.Open("postgres",dsn)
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