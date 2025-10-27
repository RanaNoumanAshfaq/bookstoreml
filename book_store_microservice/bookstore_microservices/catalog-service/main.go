package main

import (
  "encoding/json"
  "io/ioutil"
  "log"
  "net/http"
  "os"
  "strconv"
  "github.com/gorilla/mux"
)

type Book struct {
  ID string `json:"id"`
  Title string `json:"title"`
  Author string `json:"author"`
  Price float64 `json:"price"`
  Available bool `json:"available"`
}

var booksFile = "books.json"

func loadBooks() ([]Book, error) {
  var books []Book
  if _, err := os.Stat(booksFile); os.IsNotExist(err) {
    return []Book{}, nil
  }
  b, err := ioutil.ReadFile(booksFile)
  if err != nil { return nil, err }
  err = json.Unmarshal(b, &books)
  return books, err
}

func saveBooks(books []Book) error {
  b, err := json.MarshalIndent(books, "", "  ")
  if err != nil { return err }
  return ioutil.WriteFile(booksFile, b, 0644)
}

func getBooks(w http.ResponseWriter, r *http.Request) {
  books, err := loadBooks()
  if err != nil { http.Error(w, "failed", 500); return }
  json.NewEncoder(w).Encode(books)
}

func addBook(w http.ResponseWriter, r *http.Request) {
  var book Book
  if err := json.NewDecoder(r.Body).Decode(&book); err != nil { http.Error(w,"bad request",400); return }
  books, _ := loadBooks()
  // simple ID
  book.ID = strconv.Itoa(len(books)+1)
  books = append(books, book)
  _ = saveBooks(books)
  w.WriteHeader(201)
  json.NewEncoder(w).Encode(book)
}

func updateBook(w http.ResponseWriter, r *http.Request) {
  id := mux.Vars(r)["id"]
  var book Book
  if err := json.NewDecoder(r.Body).Decode(&book); err != nil { http.Error(w,"bad request",400); return }
  books, _ := loadBooks()
  for i,b := range books {
    if b.ID == id {
      book.ID = id
      books[i] = book
      _ = saveBooks(books)
      json.NewEncoder(w).Encode(book)
      return
    }
  }
  http.Error(w,"not found",404)
}

func deleteBook(w http.ResponseWriter, r *http.Request) {
  id := mux.Vars(r)["id"]
  books, _ := loadBooks()
  for i,b := range books {
    if b.ID == id {
      books = append(books[:i], books[i+1:]...)
      _ = saveBooks(books)
      w.WriteHeader(204)
      return
    }
  }
  http.Error(w,"not found",404)
}

func main() {
  r := mux.NewRouter()
  r.HandleFunc("/books", getBooks).Methods("GET")
  r.HandleFunc("/books", addBook).Methods("POST")
  r.HandleFunc("/books/{id}", updateBook).Methods("PUT")
  r.HandleFunc("/books/{id}", deleteBook).Methods("DELETE")

  port := os.Getenv("PORT")
  if port == "" { port = "3002" }
  log.Println("Catalog service running on", port)
  http.ListenAndServe(":" + port, r)
}
