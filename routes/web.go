package routes

import (
	"net/http"
	"fmt"
	"Go-Upload-Task/handler"
)

func SetupRoutes() {
	http.HandleFunc("/upload", handler.UploadFileHandler)
	fmt.Println("Routes setup completed")
}