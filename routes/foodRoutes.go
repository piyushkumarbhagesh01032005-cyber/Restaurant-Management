package routes

import (
	controllers "restaurant-management/controller"

	"github.com/gorilla/mux"
)

func FoodRoutes(r *mux.Router) {
	r.HandleFunc("/foods", controllers.GetFoods).Methods("GET")
	r.HandleFunc("/foods", controllers.CreateFood).Methods("POST")
	r.HandleFunc("/foods/{id}", controllers.DeleteFood).Methods("DELETE")
	r.HandleFunc("/foods/{id}", controllers.UpdateFood).Methods("PUT")

}
