package model

import "time"

type Order struct {
    ID         int        `json:"id"`
    Customer   string     `json:"customer"`
    Products   []Product  `json:"products"` // ✅ Perlu ditambahkan
    TotalPrice float64    `json:"total_price"`
    CreatedAt  time.Time  `json:"created_at"`
}



type Product struct {
	ID       int     `db:"id" json:"id"`
	Name     string  `db:"name" json:"name"`
	Price    float64 `db:"price" json:"price"`
	Quantity int     `db:"quantity" json:"quantity"`
}


