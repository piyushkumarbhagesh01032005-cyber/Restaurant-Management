package main

import (
	"fmt"
	"log"
	"net/http"
	"restaurant-management/database"
	"restaurant-management/routes"

	"github.com/gorilla/mux"
)

func main() {
	database.Connect()
	r := mux.NewRouter()

	r.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("---------------Register API working-------------"))
	}).Methods("GET")

	routes.AuthRoutes(r)
	routes.FoodRoutes(r)
	routes.MenuRoutes(r)
	routes.OrderRoutes(r)
	routes.OrderItemRoutes(r)
	routes.CustomerRoutes(r)

	fmt.Println("Server started at http://localhost:8082")
	log.Fatal(http.ListenAndServe(":8082", r))
}
