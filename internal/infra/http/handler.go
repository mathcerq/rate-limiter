package http

import (
	"encoding/json"
	"net/http"
)

type response struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(response{
		Message: "Requisição permitida!",
		Status:  "ok",
	})
}
