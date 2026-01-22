package controllers

import (
	"encoding/json"
	"net/http"
	"coffee-valley-api-dian/config"
	"coffee-valley-api-dian/models"
)

func GetHomeBeans(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	query := `
		SELECT DISTINCT b.id, b.name, b.description 
		FROM beans b
		INNER JOIN daily_beans db ON b.id = db.bean_id
		WHERE db.sale_price >= 0.00
	`
	
	rows, err := config.DB.Query(query)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Error fetching beans",
		})
		return
	}
	defer rows.Close()
	
	var beans []models.Bean
	for rows.Next() {
		var bean models.Bean
		rows.Scan(&bean.ID, &bean.Name, &bean.Description)
		beans = append(beans, bean)
	}
	
	json.NewEncoder(w).Encode(models.APIResponse{
		Success: true,
		Data:    beans,
	})
}

func GetAllBeans(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	rows, err := config.DB.Query("SELECT id, name, description FROM beans")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.APIResponse{
			Success: false,
			Message: "Error fetching beans",
		})
		return
	}
	defer rows.Close()
	
	var beans []models.Bean
	for rows.Next() {
		var bean models.Bean
		rows.Scan(&bean.ID, &bean.Name, &bean.Description)
		beans = append(beans, bean)
	}
	
	json.NewEncoder(w).Encode(models.APIResponse{
		Success: true,
		Data:    beans,
	})
}