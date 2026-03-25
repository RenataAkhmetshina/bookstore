package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"bookstore/models"

	"github.com/gorilla/mux"
)

var books = make(map[int]models.Book)
var booksNextID = 1

// BOOKS
func GetBooks(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page, _ := strconv.Atoi(query.Get("page"))
	if page <= 0 {
		page = 1
	}
	pageSize := 5

	title := query.Get("title")
	categoryId, _ := strconv.Atoi(query.Get("category_id"))
	authorId, _ := strconv.Atoi(query.Get("author_id"))
	price, _ := strconv.ParseFloat(query.Get("price"), 64)

	var filteredBooks []models.Book

	for _, book := range books {
		if title != "" && book.Title != title {
			continue
		}

		if categoryId != 0 && book.CategoryId != categoryId {
			continue
		}

		if authorId != 0 && book.AuthorID != authorId {
			continue
		}

		if price != 0 && book.Price != price {
			continue
		}

		filteredBooks = append(filteredBooks, book)
	}

	total := len(filteredBooks)
	start := (page - 1) * pageSize
	end := start + pageSize

	if start >= total {
		start, end = 0, 0
	} else if end > total {
		end = total
	}

	bookList := filteredBooks[start:end]

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookList)
}

func GetBookById(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "Invalid book ID", http.StatusBadRequest)
		return
	}
	_, exists := books[id]
	if !exists {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}
	bookById := books[id]
	json.NewEncoder(w).Encode(bookById)
}

func AddBook(w http.ResponseWriter, r *http.Request) {
	var book models.Book

	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	price := book.Price
	if price <= 0 {
		http.Error(w, "Price must be greater than zero", http.StatusBadGateway)
		return
	}

	categoryId := book.CategoryId
	_, categoryIdExists := categories[categoryId]
	if !categoryIdExists {
		http.Error(w, "There is no category with this id", http.StatusBadGateway)
		return
	}

	authorId := book.AuthorID
	_, authorIdExists := authors[authorId]
	if !authorIdExists {
		http.Error(w, "There is no author with this id", http.StatusBadGateway)
		return
	}

	book.ID = booksNextID
	booksNextID++
	books[book.ID] = book
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(book)
}

func UpdateBook(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "Invalid book ID", http.StatusBadRequest)
		return
	}
	_, exists := books[id]
	if !exists {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}

	var updatedBook models.Book
	if err := json.NewDecoder(r.Body).Decode(&updatedBook); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	price := updatedBook.Price
	if price <= 0 {
		http.Error(w, "Price must be greater than zero", http.StatusBadGateway)
		return
	}

	categoryId := updatedBook.CategoryId
	_, categoryIdExists := categories[categoryId]
	if !categoryIdExists {
		http.Error(w, "There is no category with this id", http.StatusBadGateway)
		return
	}

	authorId := updatedBook.AuthorID
	_, authorIdExists := authors[authorId]
	if !authorIdExists {
		http.Error(w, "There is no author with this id", http.StatusBadGateway)
		return
	}

	updatedBook.ID = id
	books[id] = updatedBook
	json.NewEncoder(w).Encode(updatedBook)
}

func DeleteBook(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])
	if err != nil {
		http.Error(w, "Invalid book ID", http.StatusBadRequest)
		return
	}
	_, exists := books[id]
	if !exists {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}
	delete(books, id)
	w.WriteHeader(http.StatusNoContent)
}
