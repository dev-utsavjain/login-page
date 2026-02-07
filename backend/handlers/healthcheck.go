package handlers

import (
	"net/http"
	"project/utils"
	"project/views"
	"time"
)

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	response := views.HealthResponse{
		Success:   true,
		Message:   "Server is running",
		Timestamp: time.Now().UTC(),
	}
	utils.SendSuccess(w, response)
}
