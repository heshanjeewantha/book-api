package tests

import (
	"book-api/controllers"
	"book-api/models"
	"book-api/storage"

	// "book-api/utils"
	// "bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"

	//"path/filepath"
	"testing"
	"time"
)

func setupTestStorage(t *testing.T) *storage.Storage {
    // Ensure data directory exists
    if err := os.MkdirAll("./data", 0755); err != nil {
        t.Fatalf("Failed to create data directory: %v", err)
    }
    store := storage.NewStorage("./data/test_books.json")
    return store
}

func TestGetBooks(t *testing.T) {
    // Setup storage
    store := setupTestStorage(t)
    defer os.Remove("./data/test_books.json") // Clean up file after test

    // Add test data
    book := models.Book{
        BookId:          "test-id",
        AuthorId:        "test-author",
        PublisherId:     "test-publisher",
        Title:           "Test Book",
        PublicationDate: models.Date{Time: time.Now()},
        ISBN:            "1234567890",
        Pages:           100,
        Genre:           "Test",
        Description:     "Test Description",
        Price:           9.99,
        Quantity:        10,
    }
    _, err := store.Create(book)
    if err != nil {
        t.Fatalf("Failed to create test book: %v", err)
    }

    // Setup request and recorder
    req, err := http.NewRequest("GET", "/books", nil)
    if err != nil {
        t.Fatal(err)
    }
    rr := httptest.NewRecorder()

    // Call the handler
    controllers.GetBooks(rr, req)

    // Check status code
    if status := rr.Code; status != http.StatusOK {
        t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
    }

    // Check response body
    var response map[string]interface{}
    if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
        t.Errorf("error decoding response: %v", err)
    }
    books, ok := response["books"].([]interface{})
    if !ok || len(books) == 0 {
        t.Error("expected at least one book in response")
    }
}

