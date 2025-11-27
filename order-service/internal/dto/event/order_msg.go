package dto

import "time"



type OrderMessage struct {
    ID        int          `json:"id"`
    Customer  string       `json:"customer"`
    Products  []ProductDTO `json:"products"`
    TotalPrice float64     `json:"total_price"`
    CreatedAt time.Time    `json:"created_at"`
}





