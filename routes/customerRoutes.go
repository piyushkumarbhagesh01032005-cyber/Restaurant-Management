package routes

import (
	controllers "restaurant-management/controller"

	"github.com/gorilla/mux"
)

func CustomerRoutes(r *mux.Router) {

	r.HandleFunc("/customers", controllers.GetCustomers).Methods("GET")
	r.HandleFunc("/customers", controllers.CreateCustomer).Methods("POST")
	r.HandleFunc("/customers/{id}", controllers.DeleteCustomer).Methods("PUT")
	r.HandleFunc("/customers/{id}", controllers.UpdateCustomer).Methods("DELETE")
}
