package routes

import (
	controllers "restaurant-management/controller"

	"github.com/gorilla/mux"
)

func OrderRoutes(r *mux.Router) {
	r.HandleFunc("/orders", controllers.GetOrders).Methods("GET")
	r.HandleFunc("/orders", controllers.CreateOrder).Methods("POST")
	r.HandleFunc("/orders{id}", controllers.DeleteOrder).Methods("PUT")
	r.HandleFunc("/orders{id}", controllers.UpdateOrder).Methods("DELETE")
}
