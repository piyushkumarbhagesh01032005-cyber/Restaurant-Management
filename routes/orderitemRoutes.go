package routes

import (
	controllers "restaurant-management/controller"

	"github.com/gorilla/mux"
)

func OrderItemRoutes(r *mux.Router) {
	r.HandleFunc("/orderitems", controllers.GetOrderItems).Methods("GET")
	r.HandleFunc("/orderitems", controllers.CreateOrderItem).Methods("POST")
	r.HandleFunc("/orderitems{id}", controllers.DeleteOrderItem).Methods("PUT")
	r.HandleFunc("/orderitems{id}", controllers.UpdateOrderItem).Methods("DELETE")
}
