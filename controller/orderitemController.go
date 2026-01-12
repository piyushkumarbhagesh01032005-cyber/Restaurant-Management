package controller

import (
	"encoding/json"
	"net/http"
	"restaurant-management/database"
	"restaurant-management/models"
	"strconv"

	"github.com/gorilla/mux"
)

var orderItems []models.OrderItem
var nextOrderItemID = 1

func GetOrderItems(w http.ResponseWriter, r *http.Request) {
	var orderItems []models.OrderItem

	rows, err := database.DB.Query("SELECT id, order_id, menu_id, quantity From orderitems")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var e models.OrderItem
		err = rows.Scan(&e.ID, &e.MenuID, &e.OrderID, &e.Quantity)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		orderItems = append(orderItems, e)

	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orderItems)
}

func CreateOrderItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var item models.OrderItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	item.ID = nextOrderItemID
	nextOrderItemID++
	orderItems = append(orderItems, item)
	json.NewEncoder(w).Encode(item)
}

func UpdateOrderItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var updatedItem models.OrderItem
	if err := json.NewDecoder(r.Body).Decode(&updatedItem); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for i, item := range orderItems {
		if item.ID == id {
			updatedItem.ID = id
			orderItems[i] = updatedItem
			json.NewEncoder(w).Encode(updatedItem)
			return
		}
	}
	http.Error(w, "Order item not found", http.StatusNotFound)
}

func DeleteOrderItem(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	for i, item := range orderItems {
		if item.ID == id {
			orderItems = append(orderItems[:i], orderItems[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "Order item not found", http.StatusNotFound)
}
