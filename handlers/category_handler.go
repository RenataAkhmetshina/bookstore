package handlers

import (
	"encoding/json"
	"net/http"

	"bookstore/models"
)

var categories = make(map[int]models.Category)

var categoriesNextID = 1

// CATEGORIES
func GetCategory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-type", "application/json")
	var categoryList []models.Category
	for _, category := range categories {
		categoryList = append(categoryList, category)
	}
	json.NewEncoder(w).Encode(categoryList)
}

func AddCategory(w http.ResponseWriter, r *http.Request) {
	var category models.Category
	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	category.ID = categoriesNextID
	categoriesNextID++
	categories[category.ID] = category
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(category)
}
