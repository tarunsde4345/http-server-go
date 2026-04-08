package main

import (
	"fmt"
	"encoding/json"
	"net/http"
	"strconv"
)

//why do  handler have a store in it? doesn't it make the site too tightly coupled?
type Handler struct {
	store ProductStore
}

func NewHandler(store ProductStore) *Handler {
	return &Handler{store: store}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /products", h.listProducts)
	mux.HandleFunc("GET /products/{id}", h.getProduct)
	mux.HandleFunc("POST /products", h.createProduct)
	mux.HandleFunc("PUT /products/{id}", h.updateProduct)
	mux.HandleFunc("DELETE /products/{id}", h.deleteProduct)
}
func (h *Handler) listProducts(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("listProducts called: method=%s path=%s\n", r.Method, r.URL.Path)
	respondJSON(w, http.StatusOK, h.store.GetAll())
}

func (h *Handler) getProduct(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("getProduct called: method=%s path=%s\n", r.Method, r.URL.Path)
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		fmt.Printf("Error parsing product ID: %v\n", err)
		respondError(w, http.StatusBadRequest, "invalid product ID")
		return
	}
	product, err := h.store.GetByID(id)
	if err != nil {
		fmt.Printf("Error retrieving product: %v\n", err)
		respondError(w, http.StatusNotFound, "product not found")
		return
	}
	respondJSON(w, http.StatusOK, product)
}

func (h *Handler) createProduct(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name  string  `json:"name"`
		Price float64 `json:"price"`
	}
	fmt.Printf("createProduct called: method=%s path=%s\n", r.Method, r.URL.Path)
	fmt.Printf("Request body: %v\n", r.Body)
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		fmt.Printf("Error decoding request body: %v\n", err)
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	product := h.store.Create(input.Name, input.Price)
	respondJSON(w, http.StatusCreated, product)
}

func (h *Handler) updateProduct(w http.ResponseWriter, r *http.Request) {
	// Similar to createProduct but also parses the ID and updates the existing product
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		fmt.Printf("Error parsing product ID: %v\n", err)
		respondError(w, http.StatusBadRequest, "invalid product ID")
		return
	}

	var input struct {
		Name  string  `json:"name"`
		Price float64 `json:"price"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		fmt.Printf("Error decoding request body: %v\n", err)
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	updatedProduct, err := h.store.Update(id, input.Name, input.Price)
	if err != nil {
		fmt.Printf("Error updating product: %v\n", err)
		respondError(w, http.StatusNotFound, "product not found")
		return
	}
	respondJSON(w, http.StatusOK, updatedProduct)
}

func (h *Handler) deleteProduct(w http.ResponseWriter, r *http.Request) {
	// Parses the ID and deletes the product from the store
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		fmt.Printf("Error parsing product ID: %v\n", err)
		respondError(w, http.StatusBadRequest, "invalid product ID")
		return
	}
	if err := h.store.Delete(id); err != nil {
		fmt.Printf("Error deleting product: %v\n", err)
		respondError(w, http.StatusNotFound, "product not found")
		return
	}
	respondJSON(w, http.StatusNoContent, nil)
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, data string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"success": false, "error": data})
}
