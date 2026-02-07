package handlers

import (
	"encoding/json"
	"net/http"
	"project/db"
	"project/models"
	"project/utils"
	"project/views"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req views.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.SendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.UsernameOrEmail == "" || req.Password == "" {
		utils.SendError(w, "Username/email and password are required", http.StatusBadRequest)
		return
	}

	var user models.User
	err := db.DB.Where("username = ? OR email = ?", req.UsernameOrEmail, req.UsernameOrEmail).First(&user).Error
	if err != nil {
		utils.SendError(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// NOTE: In production, compare hashed passwords using bcrypt or similar
	if user.Password != req.Password {
		utils.SendError(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// TODO: Generate JWT or session token here
	token := "placeholder-jwt-token"

	utils.SendSuccess(w, views.LoginResponse{
		Success: true,
		Message: "Login successful",
		Token:   token,
	})
}
