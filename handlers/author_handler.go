package handlers

import (
	"encoding/json"
	"net/http"

	"bookstore/models"
)

var authors = make(map[int]models.Author)

var authorsNextID = 1

// AUTHORS
func GetAuthor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var authorList []models.Author
	for _, author := range authors {
		authorList = append(authorList, author)
	}
	json.NewEncoder(w).Encode(authorList)
}

func AddAuthor(w http.ResponseWriter, r *http.Request) {
	var author models.Author
	if err := json.NewDecoder(r.Body).Decode(&author); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	author.ID = authorsNextID
	authorsNextID++
	authors[author.ID] = author
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(author)
}
