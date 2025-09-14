package main

import (
	"fmt"
	"go-jwt-generator/handlers"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file:", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/generate", handlers.Generate)
	http.HandleFunc("/validate", handlers.Validate)
	http.HandleFunc("/parse", handlers.Parse)

	fmt.Println("Server is running on port", port)
	http.ListenAndServe(":"+port, nil)

}
