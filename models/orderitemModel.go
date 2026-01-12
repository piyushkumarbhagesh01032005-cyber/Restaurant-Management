package models

type OrderItem struct {
	ID       int `json:"id"`
	OrderID  int `json:"order_id"`
	MenuID   int `json:"menu_id"`
	Quantity int `json:"quantity"`
}
