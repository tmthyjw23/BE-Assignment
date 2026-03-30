package handler

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// Handler untuk proses upload
func UploadFileHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Batasi ukuran file (misal: 10MB)
	r.ParseMultipartForm(10 << 20)

	// 2. Ambil file dari form input dengan name "myFile"
	file, handler, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Error retrieving the file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	fmt.Printf("Uploaded File: %+v\n", handler.Filename)
	fmt.Printf("File Size: %+v\n", handler.Size)

	// 3. Buat folder 'uploads' jika belum ada
	os.MkdirAll("./uploads", os.ModePerm)

	// 4. Simpan file ke direktori tujuan
	dst, err := os.Create(filepath.Join("./uploads", handler.Filename))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// 5. Copy isi file ke file tujuan
	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Fprintf(w, "Successfully Uploaded File: %s\n", handler.Filename)
}