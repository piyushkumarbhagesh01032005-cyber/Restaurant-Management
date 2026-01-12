package controller

import (
	"encoding/json"
	"net/http"

	"restaurant-management/database"
	"restaurant-management/models"
	"strconv"

	"github.com/gorilla/mux"
)

var foods []models.Food
var nextID = 1

func GetFoods(w http.ResponseWriter, r *http.Request) {
	var foods []models.Food

	rows, err := database.DB.Query("SELECT id, name, price, category, quantity FROM foods")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var f models.Food
		err = rows.Scan(&f.ID, &f.Name, &f.Price, &f.Category, &f.Quantity)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		foods = append(foods, f)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(foods)
}

func CreateFood(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var food models.Food
	if err := json.NewDecoder(r.Body).Decode(&food); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	food.ID = nextID
	nextID++
	foods = append(foods, food)
	json.NewEncoder(w).Encode(food)
}

func UpdateFood(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var updatedFood models.Food
	if err := json.NewDecoder(r.Body).Decode(&updatedFood); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	for i, food := range foods {
		if food.ID == id {
			updatedFood.ID = id
			foods[i] = updatedFood
			json.NewEncoder(w).Encode(updatedFood)
			return
		}
	}
	http.Error(w, "Food not found", http.StatusNotFound)
}

func DeleteFood(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	for i, food := range foods {
		if food.ID == id {
			foods = append(foods[:i], foods[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "Food not found", http.StatusNotFound)
}
