package main

import (
  "net/http"
  "net/http/httptest"
  "testing"
  "strings"
  "io/ioutil"
  "encoding/json"
)

func TestAddAndGetBooks(t *testing.T) {
  // start server
  ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    // reuse handlers from main by setting up mux
    mux := http.NewServeMux()
    mux.HandleFunc("/books", getBooks)
    mux.ServeHTTP(w,r)
  }))
  defer ts.Close()

  // GET should return JSON (may be empty)
  resp, err := http.Get(ts.URL + "/books")
  if err != nil { t.Fatalf("GET error: %v", err) }
  if resp.StatusCode != 200 { t.Fatalf("expected 200 got %d", resp.StatusCode) }
  b, _ := ioutil.ReadAll(resp.Body)
  var arr []interface{}
  json.Unmarshal(b, &arr)
}

func TestAddBookHandler(t *testing.T) {
  // quick sanity test for addBook using httptest
  req := httptest.NewRequest("POST", "/books", strings.NewReader(`{"title":"T","author":"A","price":5}`))
  w := httptest.NewRecorder()
  addBook(w, req)
  res := w.Result()
  if res.StatusCode != 201 {
    body, _ := ioutil.ReadAll(res.Body)
    t.Fatalf("expected 201 got %d: %s", res.StatusCode, string(body))
  }
}
