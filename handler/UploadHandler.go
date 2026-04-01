package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	// "path/filepath"
	"time"
)

// Handler untuk proses upload
func UploadFileHandler(w http.ResponseWriter, r *http.Request) {
	// Only allow POST method
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// batasi ukuran file yang diupload (misalnya 10MB)
	r.ParseMultipartForm(10 << 20) // 10MB
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "File too large", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Error retrieving the file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// batasi jenis file yang diizinkan (misalnya hanya gambar)
	buffer := make([]byte, 512)
	_, err = file.Read(buffer)
	if err != nil {
		http.Error(w, "Error reading the file", http.StatusInternalServerError)
		return
	}

	fileType := http.DetectContentType(buffer)
	fmt.Println("Detected file type:", fileType)

	allowed := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
	}

	if !allowed[fileType] {
		http.Error(w, "File type not allowed", http.StatusBadRequest)
		return
	}

	ext := ""

	if fileType == "image/jpeg" {
		ext = ".jpg"
	} else if fileType == "image/png" {
		ext = ".png"
	}

	file.Seek(0,0)

	// Checklist
	// Batasi penamaan file
	now := time.Now().Format("2006-01-02_15-04-05")
	filename := now + ext
	fmt.Println("Uploaded file:", filename)
	fmt.Println("File size:", header.Size)
	fmt.Println("MIME Header:", header.Header)

	// create destination file
	dst, err := os.Create("./uploads/" + filename)
	if err != nil {
		http.Error(w, "Error creating the file", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// copy the uploaded file to the destination file
	_, err = io.Copy(dst, file)
	if err != nil {
		http.Error(w, "Error saving the file", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("File uploaded successfully"))
}