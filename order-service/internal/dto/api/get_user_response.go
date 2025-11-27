package api

type GetByIDResponse struct {
	ID       int    `json:"id"`
	ItemName string `json:"item_name"`
	Quantity int    `json:"quantity"`
}
