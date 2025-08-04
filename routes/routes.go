package routes

import (
    "book-api/controllers"
    "github.com/gorilla/mux"
)

// SetupRoutes configures all API routes
func SetupRoutes() *mux.Router {
    router := mux.NewRouter()

    // Book endpoints
	router.HandleFunc("/books/search", controllers.SearchBooks).Methods("GET")
    router.HandleFunc("/books", controllers.GetBooks).Methods("GET")
    router.HandleFunc("/books", controllers.CreateBook).Methods("POST")
    router.HandleFunc("/books/{id}", controllers.GetBook).Methods("GET")
    router.HandleFunc("/books/{id}", controllers.UpdateBook).Methods("PUT")
    router.HandleFunc("/books/{id}", controllers.DeleteBook).Methods("DELETE")
    

    return router
}