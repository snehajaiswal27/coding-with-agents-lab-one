package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"sort"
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
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	genre := strings.TrimSpace(r.URL.Query().Get("genre"))
	minRatingStr := r.URL.Query().Get("minRating")
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")

	minRating := 0
	if minRatingStr != "" {
		if v, err := strconv.Atoi(minRatingStr); err == nil {
			minRating = v
		}
	}
	page := 1
	if v, err := strconv.Atoi(pageStr); err == nil && v > 0 {
		page = v
	}
	limit := 12
	if v, err := strconv.Atoi(limitStr); err == nil && v > 0 {
		limit = v
	}

	mu.Lock()
	defer mu.Unlock()

	filtered := make([]Book, 0, len(books))
	for _, b := range books {
		if q != "" {
			haystack := strings.ToLower(b.Title + " " + b.Author)
			if !strings.Contains(haystack, q) {
				continue
			}
		}
		if genre != "" && b.Genre != genre {
			continue
		}
		if minRating > 0 {
			if len(b.Reviews) == 0 {
				continue
			}
			if computeAvgRating(b) < float64(minRating) {
				continue
			}
		}
		filtered = append(filtered, b)
	}

	totalCount := len(filtered)
	totalPages := int(math.Ceil(float64(totalCount) / float64(limit)))
	if totalPages < 1 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}

	start := (page - 1) * limit
	end := start + limit
	if end > totalCount {
		end = totalCount
	}
	pageBooks := filtered[start:end]

	result := make([]BookWithRating, len(pageBooks))
	for i, b := range pageBooks {
		result[i] = BookWithRating{Book: b, AverageRating: computeAvgRating(b)}
	}

	jsonOK(w, BooksPageResponse{
		Books:      result,
		TotalCount: totalCount,
		Page:       page,
		TotalPages: totalPages,
	})
}

func handleGetGenres(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	seen := map[string]bool{}
	var genres []string
	for _, b := range books {
		if b.Genre != "" && !seen[b.Genre] {
			seen[b.Genre] = true
			genres = append(genres, b.Genre)
		}
	}
	sort.Strings(genres)
	if genres == nil {
		genres = []string{}
	}
	jsonOK(w, genres)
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
	mux.HandleFunc("GET /api/genres", handleGetGenres)

	mux.Handle("/", http.FileServer(http.Dir("../frontend/public")))

	log.Println("ShelfLife server running on http://localhost:8888")
	log.Fatal(http.ListenAndServe(":8888", mux))
}
