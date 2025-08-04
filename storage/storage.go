package storage

import (
	"book-api/models"
	"encoding/json"
	"io/ioutil"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"

	"github.com/google/uuid"
)

type Storage struct {
    FilePath string
}

func NewStorage(filePath string) *Storage {
    return &Storage{FilePath: filePath}
}

func (s *Storage) readBooks() ([]models.Book, error) {  //use slices
    data, err := ioutil.ReadFile(s.FilePath)
    if err != nil {
        if os.IsNotExist(err) {
            return []models.Book{}, nil
        }
        return nil, err
    }
    var books []models.Book
    err = json.Unmarshal(data, &books)
    return books, err
}

func (s *Storage) writeBooks(books []models.Book) error {
    data, err := json.MarshalIndent(books, "", "  ")
    if err != nil {
        return err
    }
    return ioutil.WriteFile(s.FilePath, data, 0644)
}

func (s *Storage) GetAll() ([]models.Book, error) {
    return s.readBooks()
}

func (s *Storage) Create(book models.Book) (models.Book, error) {
    books, err := s.readBooks()
    if err != nil {
        return models.Book{}, err
    }
    book.BookId = uuid.New().String()
    books = append(books, book)
    err = s.writeBooks(books)
    return book, err
}

func (s *Storage) GetByID(id string) (models.Book, bool, error) {
    books, err := s.readBooks()
    if err != nil {
        return models.Book{}, false, err
    }
    for _, book := range books {
        if book.BookId == id {
            return book, true, nil
        }
    }
    return models.Book{}, false, nil
}

func (s *Storage) Update(id string, updatedBook models.Book) (models.Book, bool, error) {
    books, err := s.readBooks()
    if err != nil {
        return models.Book{}, false, err
    }
    for i, book := range books {
        if book.BookId == id {
            updatedBook.BookId = id
            books[i] = updatedBook
            err = s.writeBooks(books)
            return updatedBook, true, err
        }
    }
    return models.Book{}, false, nil
}

func (s *Storage) Delete(id string) (bool, error) {
    books, err := s.readBooks()
    if err != nil {
        return false, err
    }
    for i, book := range books {
        if book.BookId == id {
            books = append(books[:i], books[i+1:]...)
            err = s.writeBooks(books)
            return true, err
        }
    }
    return false, nil
}

func (s *Storage) Search(keyword string) ([]models.Book, error) {
    books, err := s.readBooks()
    if err != nil {
        return nil, err
    }
    log.Printf("Searching for keyword: %s, total books: %d", keyword, len(books))

    // Convert keyword to lowercase once for efficiency
    keyword = strings.ToLower(keyword)

    // Get the number of CPU cores to decide how many goroutines to spawn
    numCPU := runtime.NumCPU()
    chunkSize := (len(books) + numCPU - 1) / numCPU // Divide the books evenly among CPU cores

    // Create a buffered channel to hold search results
    resultChan := make(chan []models.Book, numCPU)

    var wg sync.WaitGroup // Wait group to wait for all goroutines to finish

    for i := 0; i < len(books); i += chunkSize {
        end := i + chunkSize
        if end > len(books) {
            end = len(books)
        }

        // Launch a goroutine for each chunk of books
        wg.Add(1)
        go func(chunk []models.Book) {
            defer wg.Done()
            var matches []models.Book
            for _, book := range chunk {
                titleLower := strings.ToLower(book.Title)
                descLower := strings.ToLower(book.Description)
                if strings.Contains(titleLower, keyword) || strings.Contains(descLower, keyword) {
                    matches = append(matches, book)
                    log.Printf("Match found: %s", book.Title)
                }
            }
            resultChan <- matches
        }(books[i:end])
    }

    // Wait for all goroutines to finish before closing the channel
    go func() {
        wg.Wait()
        close(resultChan)
    }()

    // Collect results from the channel
    var results []models.Book
    for chunkResults := range resultChan {
        results = append(results, chunkResults...)
    }

    log.Printf("Search completed, found %d results", len(results))
    return results, nil
}




