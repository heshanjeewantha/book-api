# Book API

This is a simple Book API built with Go (Golang). It provides endpoints to manage books, including creating, reading, updating, and deleting book records.

## Features
- Add new books
- Retrieve book details
- Update book information
- Delete books

## Prerequisites

- Go 1.18 or higher
- Docker (optional)

## Running the Application

### Without Docker

1. Clone the repository
2. Navigate to the project directory
3. Run the application:

```
go run main.go
```

### With Docker

1. Clone the repository
2. Navigate to the project directory
3. Build and run the Docker container: 
    ```
      docker build -t book-api:latest .
      docker run -p 8080:8080 book-api:latest

     ```

###  With  Kubernetes (Minikube)
1. Start Minikube:
     minikube start --driver=docker  # Use docker driver if Hyper-V isn’t available
2. Set Docker environment to Minikube:
     & minikube -p minikube docker-env | Invoke-Expression  # PowerShell
3. Build the Docker image in Minikube:
     docker build -t book-api:latest .
4. Apply Kubernetes manifests:

    kubectl apply -f kubernetes/deployment.yaml
    kubectl apply -f kubernetes/service.yaml
    kubectl apply -f kubernetes/ingress.yaml
5. Enable Ingress:

    minikube addons enable ingress
6. Update C:\Windows\System32\drivers\etc\hosts (as Administrator):
      127.0.0.1 book-api.local
7. Run Minikube tunnel (in a separate terminal):

     minikube tunnel
8. Test the API:
     curl http://book-api.local/books

## API Endpoints

- `GET /books`: Get all books (supports pagination with `limit` and `offset` query parameters)
- `POST /books`: Create a new book
- `GET /books/{id}`: Get a book by ID
- `PUT /books/{id}`: Update a book by ID
- `DELETE /books/{id}`: Delete a book by ID
- `GET /books/search?q={keyword}`: Search books by keyword in title and description

## Testing

Run the unit tests with:

```
go test ./tests -v

```

## Example Book JSON

```json
{
  "bookId": "bb329a31-6b1e-4daa-87ee-71631aa05866",
  "authorId": "e0d91f68-a183-477d-8aa4-1f44ccc78a70",
  "publisherId": "2f7b19e9-b268-4440-a15b-bed8177ed607",
  "title": "The Great Gatsby",
  "publicationDate": "1925-04-10",
  "isbn": "9780743273565",
  "pages": 180,
  "genre": "Novel",
  "description": "Set in the 1920s, this classic novel explores themes of wealth, love, and the American Dream.",
  "price": 15.99,
  "quantity": 5
}
```

## Project Structure
book-api/
├── main.go
├── controllers/
│   └── book.go
├── routes/
│   └── routes.go
├── storage/
│   └── storage.go
├── models/
│   └── book.go
├── utils/
│   └── utils.go
├── data/
│   └── books.json
├── tests/
│   └── book_test.go
├── kubernetes/
│   ├── deployment.yaml
│   ├── service.yaml
│   └── ingress.yaml
├── Dockerfile
└── README.md   

## Notes
The search functionality uses Go’s goroutines and channels for concurrent processing.
Pagination is implemented on the GET /books endpoint.
Kubernetes deployment uses an EmptyDir volume for temporary data storage in /root/data.
Built and tested by Heshan Jeewantha.

## Troubleshooting

Docker: Ensure the image is built before running (docker build first).
Kubernetes: If pods show ErrImagePull, rebuild the image in Minikube’s Docker env.
Ingress: Keep minikube tunnel running and verify 127.0.0.1 book-api.local in hosts.