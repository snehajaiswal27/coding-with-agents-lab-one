package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func jsonError(w http.ResponseWriter, message string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func jsonOK(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func handleGetBooks(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	jsonOK(w, books)
}

func handleCreateBook(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title    string `json:"title"`
		Author   string `json:"author"`
		Genre    string `json:"genre"`
		CoverURL string `json:"cover_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(input.Title)
	author := strings.TrimSpace(input.Author)
	if title == "" || author == "" {
		jsonError(w, "Title and author are required", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	book := Book{
		ID:        nextBookID(),
		Title:     title,
		Author:    author,
		Genre:     strings.TrimSpace(input.Genre),
		CoverURL:  strings.TrimSpace(input.CoverURL),
		CreatedAt: time.Now(),
		Reviews:   []Review{},
	}
	books = append(books, book)

	if err := saveData(); err != nil {
		jsonError(w, "Failed to save data", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	jsonOK(w, book)
}

func handleGetBook(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonError(w, "Invalid book ID", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	book := findBook(id)
	if book == nil {
		jsonError(w, "Book not found", http.StatusNotFound)
		return
	}
	jsonOK(w, book)
}

func handleCreateReview(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		jsonError(w, "Invalid book ID", http.StatusBadRequest)
		return
	}

	var input struct {
		Rating int    `json:"rating"`
		Text   string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		jsonError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if input.Rating < 1 || input.Rating > 5 {
		jsonError(w, "Rating must be between 1 and 5", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	book := findBook(id)
	if book == nil {
		jsonError(w, "Book not found", http.StatusNotFound)
		return
	}

	review := Review{
		ID:        nextReviewID(),
		BookID:    id,
		Rating:    input.Rating,
		Text:      strings.TrimSpace(input.Text),
		CreatedAt: time.Now(),
	}
	book.Reviews = append(book.Reviews, review)

	if err := saveData(); err != nil {
		jsonError(w, "Failed to save data", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	jsonOK(w, review)
}

func handleGetStats(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	totalBooks := len(books)
	totalReviews := 0
	ratingSum := 0
	genreCount := map[string]int{}

	for _, b := range books {
		totalReviews += len(b.Reviews)
		for _, rv := range b.Reviews {
			ratingSum += rv.Rating
		}
		if b.Genre != "" {
			genreCount[b.Genre]++
		}
	}

	avgRating := 0.0
	if totalReviews > 0 {
		avgRating = float64(ratingSum) / float64(totalReviews)
	}

	jsonOK(w, map[string]any{
		"total_books":     totalBooks,
		"total_reviews":   totalReviews,
		"average_rating":  fmt.Sprintf("%.1f", avgRating),
		"genre_breakdown": genreCount,
	})
}

func main() {
	if err := loadData(); err != nil {
		log.Fatalf("Failed to load data: %v", err)
	}
	log.Printf("Loaded %d books", len(books))

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/books", handleGetBooks)
	mux.HandleFunc("POST /api/books", handleCreateBook)
	mux.HandleFunc("GET /api/books/{id}", handleGetBook)
	mux.HandleFunc("POST /api/books/{id}/reviews", handleCreateReview)
	mux.HandleFunc("GET /api/stats", handleGetStats)

	mux.Handle("/", http.FileServer(http.Dir("../frontend/public")))

	log.Println("ShelfLife server running on http://localhost:8888")
	log.Fatal(http.ListenAndServe(":8888", mux))
}
