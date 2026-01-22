package controllers

import (
	"coffee-valley-api-dian/config"
	"coffee-valley-api-dian/models"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func GetUploads(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := config.DB.Query("SELECT id, title, author, file_name, file_path, uploaded_at FROM uploads ORDER BY uploaded_at DESC")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Error fetching uploads",
		})
		return
	}
	defer rows.Close()

	var uploads []models.Upload
	for rows.Next() {
		var u models.Upload
		if err := rows.Scan(&u.ID, &u.Title, &u.Author, &u.FileName, &u.FilePath, &u.UploadedAt); err != nil {
			continue
		}
		uploads = append(uploads, u)
	}

	json.NewEncoder(w).Encode(models.APIResponse{
		Success: true,
		Data:    uploads,
	})
}

func UploadFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	//max 10 mb
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Error parsing form",
		})
		return
	}

	title := r.FormValue("title")
	author := r.FormValue("author")

	if title == "" || author == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Title and author are required",
		})
		return
	}

	file, handler, err := r.FormFile("file")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Error retrieving file",
		})
		return
	}
	defer file.Close()

	os.MkdirAll("./uploads", os.ModePerm)

	// Generate filename with timestamp -> if duplicate name, not overwrite
	filename := time.Now().Format("20060102150405") + "_" + handler.Filename
	filepath := filepath.Join("uploads", filename)

	dst, err := os.Create(filepath)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Error saving file",
		})
		return
	}
	defer dst.Close()

	_, err = io.Copy(dst, file)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Error saving file",
		})
		return
	}

	result, err := config.DB.Exec(
		"INSERT INTO uploads (title, author, file_name, file_path, uploaded_at) VALUES (?, ?, ?, ?, ?)",
		title, author, handler.Filename, filepath, time.Now(),
	)

	if err != nil {
		// delete the saved file if db insert fails
		os.Remove(filepath)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Error saving file info to database",
		})
		return
	}

	id, _ := result.LastInsertId()

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.APIResponse{
		Success: true,
		Message: "File uploaded successfully",
		Data: models.Upload{
			ID:         int(id),
			Title:      title,
			Author:     author,
			FileName:   handler.Filename,
			FilePath:   filepath,
			UploadedAt: time.Now(),
		},
	})
}