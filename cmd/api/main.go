package main

import (
	"ec_backend/internal/handlers"
	"fmt"
	"net/http"
)

func main() {
	router := handlers.Router()
	fmt.Println("Starting server on :8080")
	http.ListenAndServe(":8080", router)
}
