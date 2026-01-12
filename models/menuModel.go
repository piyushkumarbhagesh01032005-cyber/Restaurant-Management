package models

type Menu struct {
	ID       int  `json:"id"`
	FoodId   int  `json:"food_id"`
	ISActive bool `json:"is_active"`
}
