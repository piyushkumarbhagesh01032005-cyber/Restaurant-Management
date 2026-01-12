package routes

import (
	controllers "restaurant-management/controller"

	"github.com/gorilla/mux"
)

func MenuRoutes(r *mux.Router) {
	r.HandleFunc("/menus", controllers.GetMenus).Methods("GET")
	r.HandleFunc("/menus", controllers.CreateMenu).Methods("POST")
	r.HandleFunc("/menus{id}", controllers.DeleteMenu).Methods("PUT")
	r.HandleFunc("/menus{id}", controllers.UpdateMenu).Methods("DELETE")
}
