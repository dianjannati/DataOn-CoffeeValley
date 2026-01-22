package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"coffee-valley-api-dian/config"
	"coffee-valley-api-dian/models"
	"github.com/gorilla/mux"
)

func GetDistributors(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	rows, err := config.DB.Query("SELECT id, name, address, phone, email FROM distributors")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Error fetching distributors",
		})
		return
	}
	defer rows.Close()
	
	var distributors []models.Distributor
	for rows.Next() {
		var d models.Distributor
		rows.Scan(&d.ID, &d.Name, &d.Address, &d.Phone, &d.Email)
		distributors = append(distributors, d)
	}
	
	json.NewEncoder(w).Encode(models.APIResponse{
		Success: true,
		Data:    distributors,
	})
}

func GetDistributor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	vars := mux.Vars(r)
	id := vars["id"]
	
	var distributor models.Distributor
	err := config.DB.QueryRow("SELECT id, name, address, phone, email FROM distributors WHERE id = ?", id).
		Scan(&distributor.ID, &distributor.Name, &distributor.Address, &distributor.Phone, &distributor.Email)
	
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Distributor not found",
		})
		return
	}
	
	json.NewEncoder(w).Encode(models.APIResponse{
		Success: true,
		Data:    distributor,
	})
}

func CreateDistributor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	var distributor models.Distributor
	if err := json.NewDecoder(r.Body).Decode(&distributor); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Invalid request",
		})
		return
	}
	
	result, err := config.DB.Exec("INSERT INTO distributors (name, address, phone, email) VALUES (?, ?, ?, ?)",
		distributor.Name, distributor.Address, distributor.Phone, distributor.Email)
	
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Error creating distributor",
		})
		return
	}
	
	id, _ := result.LastInsertId()
	distributor.ID = int(id)
	
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(models.APIResponse{
		Success: true,
		Message: "Distributor created successfully",
		Data:    distributor,
	})
}

func UpdateDistributor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	vars := mux.Vars(r)
	id := vars["id"]
	
	var distributor models.Distributor
	if err := json.NewDecoder(r.Body).Decode(&distributor); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Invalid request",
		})
		return
	}
	
	_, err := config.DB.Exec("UPDATE distributors SET name = ?, address = ?, phone = ?, email = ? WHERE id = ?",
		distributor.Name, distributor.Address, distributor.Phone, distributor.Email, id)
	
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Error updating distributor",
		})
		return
	}
	
	idInt, _ := strconv.Atoi(id)
	distributor.ID = idInt
	
	json.NewEncoder(w).Encode(models.APIResponse{
		Success: true,
		Message: "Distributor updated successfully",
		Data:    distributor,
	})
}

func DeleteDistributor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	vars := mux.Vars(r)
	id := vars["id"]
	
	_, err := config.DB.Exec("DELETE FROM distributors WHERE id = ?", id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Error deleting distributor",
		})
		return
	}
	
	json.NewEncoder(w).Encode(models.APIResponse{
		Success: true,
		Message: "Distributor deleted successfully",
	})
}