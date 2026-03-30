package main

import (
	"fmt"
	"net/http"
	"Go-Upload-Task/routes"
)

func main() {
	routes.SetupRoutes()

	fmt.Println("Server started at :8080")
	http.ListenAndServe(":8080", nil)
}