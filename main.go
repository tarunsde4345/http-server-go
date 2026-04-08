package main

import (
  "fmt"
  "net/http"
)

func main() {
  store := NewStore()
  handler := NewHandler(store)

  mux := http.NewServeMux()
  mux.HandleFunc("GET /health", healthHandler)
  handler.RegisterRoutes(mux)


  fmt.Println("Server starting on localhost:8080")
  http.ListenAndServe(":8080", mux)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
  w.Header().Set("Content-Type", "application/json")
  w.WriteHeader(http.StatusOK)
  fmt.Fprintln(w, `{"status": "OK"}`)
}