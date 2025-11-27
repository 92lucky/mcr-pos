package api


type CreateOrderRequest struct {
    UserID int `json:"user_id"`
    Items  []int `json:"items"`
}
