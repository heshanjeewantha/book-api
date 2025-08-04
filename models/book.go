package models

import (
    "time"
)

// Date type to handle custom date format
type Date struct {
    time.Time
}

// Book represents the book entity structure
type Book struct {
    BookId          string  `json:"bookId"`
    AuthorId        string  `json:"authorId"`
    PublisherId     string  `json:"publisherId"`
    Title           string  `json:"title"`
    PublicationDate Date    `json:"publicationDate"`
    ISBN            string  `json:"isbn"`
    Pages           int     `json:"pages"`
    Genre           string  `json:"genre"`
    Description     string  `json:"description"`
    Price           float64 `json:"price"`
    Quantity        int     `json:"quantity"`
}

// UnmarshalJSON customizes how Date is parsed from JSON
func (d *Date) UnmarshalJSON(b []byte) error {
    // Remove quotes from the string
    s := string(b)
    s = s[1 : len(s)-1] // Remove surrounding quotes
    
    // Parse the date in YYYY-MM-DD format
    t, err := time.Parse("2006-01-02", s)
    if err != nil {
        return err
    }
    d.Time = t
    return nil
}

// MarshalJSON customizes how Date is written to JSON
func (d Date) MarshalJSON() ([]byte, error) {
    return []byte(`"` + d.Time.Format("2006-01-02") + `"`), nil
}