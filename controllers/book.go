package controllers

import (
	"book-api/models"
	"book-api/storage"
	"book-api/utils"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

var store = storage.NewStorage("./data/books.json")

func GetBooks(w http.ResponseWriter, r *http.Request) {
    books, err := store.GetAll()
    if err != nil {
        utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
        return
    }

    // Pagination parameters
    limitStr := r.URL.Query().Get("limit")
    offsetStr := r.URL.Query().Get("offset")
    
    limit, _ := strconv.Atoi(limitStr)
    if limit <= 0 {
        limit = 10 // Default limit
    }
    offset, _ := strconv.Atoi(offsetStr)
    if offset < 0 {
        offset = 0 // Default offset
    }

    // Apply pagination
    total := len(books)
    if offset > total {
        offset = total
    }
    end := offset + limit
    if end > total {
        end = total
    }
    paginatedBooks := books[offset:end]

    // Response with pagination metadata
    response := map[string]interface{}{
        "books":      paginatedBooks,
        "total":      total,
        "limit":      limit,
        "offset":     offset,
    }
    utils.RespondWithJSON(w, http.StatusOK, response)
}
func CreateBook(w http.ResponseWriter, r *http.Request) {
    var book models.Book
    if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
        utils.RespondWithError(w, http.StatusBadRequest, "Invalid request payload: "+err.Error())
        return
    }
    
    if book.PublicationDate.IsZero() {
        book.PublicationDate = models.Date{time.Now()}
    }
    
    createdBook, err := store.Create(book)
    if err != nil {
        utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
        return
    }
    utils.RespondWithJSON(w, http.StatusCreated, createdBook)
}

func GetBook(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    book, found, err := store.GetByID(vars["id"])
    if err != nil {
        utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
        return
    }
    if !found {
        utils.RespondWithError(w, http.StatusNotFound, "Book not found")
        return
    }
    utils.RespondWithJSON(w, http.StatusOK, book)
}

func UpdateBook(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    var book models.Book
    if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
        utils.RespondWithError(w, http.StatusBadRequest, err.Error())
        return
    }
    
    updatedBook, found, err := store.Update(vars["id"], book)
    if err != nil {
        utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
        return
    }
    if !found {
        utils.RespondWithError(w, http.StatusNotFound, "Book not found")
        return
    }
    utils.RespondWithJSON(w, http.StatusOK, updatedBook)
}

func DeleteBook(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    found, err := store.Delete(vars["id"])
    if err != nil {
        utils.RespondWithError(w, http.StatusInternalServerError, err.Error())
        return
    }
    if !found {
        utils.RespondWithError(w, http.StatusNotFound, "Book not found")
        return
    }
    w.WriteHeader(http.StatusNoContent)
}

func SearchBooks(w http.ResponseWriter, r *http.Request) {
    query := r.URL.Query().Get("q")
    if query == "" {
        utils.RespondWithError(w, http.StatusBadRequest, "Query parameter 'q' is required")
        return
    }

    query = strings.ToLower(query)
    results, err := store.Search(query)
    if err != nil {
        utils.RespondWithError(w, http.StatusInternalServerError, "Failed to search books: "+err.Error())
        return
    }

    utils.RespondWithJSON(w, http.StatusOK, results)
}
