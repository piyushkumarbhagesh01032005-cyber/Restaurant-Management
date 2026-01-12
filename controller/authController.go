package controller

import (
	"encoding/json"
	"net/http"
	"restaurant-management/database"
	"restaurant-management/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtKey = []byte("my secret key")

func Register(w http.ResponseWriter, r *http.Request) {
	var user models.User

	json.NewDecoder(r.Body).Decode(&user)

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(user.Password), 8)
	user.Password = string(hashedPassword)

	_, err := database.DB.Exec("INSERT INTO users(name,email,password) VALUES(?,?,?)", user.Name, user.Email, user.Password)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte("user registered successfully"))
}

func Login(w http.ResponseWriter, r *http.Request) {
	var creds models.User

	json.NewDecoder(r.Body).Decode(&creds)

	var user models.User
	err := database.DB.QueryRow("SELECT id, name, email, password FROM users WHERE email=?",
		creds.Email).Scan(&user.ID, &user.Name, &user.Email, &user.Password)

	if err != nil {
		http.Error(w, "user not found", http.StatusInternalServerError)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(creds.Password))
	if err != nil {
		http.Error(w, "Invalid password", http.StatusUnauthorized)
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenString, _ := token.SignedString(jwtKey)

	w.Header().Set("content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": tokenString})
}
