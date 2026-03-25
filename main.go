package main

import (
	"log"
	"net/http"

	"bookstore/handlers"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()

	// Books
	r.HandleFunc("/books", handlers.GetBooks).Methods("GET")
	r.HandleFunc("/books/{id}", handlers.GetBookById).Methods("GET")
	r.HandleFunc("/books", handlers.AddBook).Methods("POST")
	r.HandleFunc("/books/{id}", handlers.UpdateBook).Methods("PUT")
	r.HandleFunc("/books/{id}", handlers.DeleteBook).Methods("DELETE")

	// Authors
	r.HandleFunc("/authors", handlers.GetAuthor).Methods("GET")
	r.HandleFunc("/authors", handlers.AddAuthor).Methods("POST")

	// Categories
	r.HandleFunc("/categories", handlers.GetCategory).Methods("GET")
	r.HandleFunc("/categories", handlers.AddCategory).Methods("POST")

	log.Println("Server running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
