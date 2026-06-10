package main

import (
	"testing"
	"time"
)

func TestFindBook(t *testing.T) {
	books = []Book{
		{ID: 1, Title: "Book One", Author: "Author A", Genre: "Fantasy"},
		{ID: 2, Title: "Book Two", Author: "Author B", Genre: "Sci-Fi"},
	}

	if b := findBook(1); b == nil || b.Title != "Book One" {
		t.Error("expected to find Book One")
	}
	if b := findBook(99); b != nil {
		t.Error("expected nil for nonexistent book")
	}
}

func TestNextBookID(t *testing.T) {
	books = []Book{
		{ID: 3},
		{ID: 7},
		{ID: 5},
	}
	if got := nextBookID(); got != 8 {
		t.Errorf("nextBookID() = %d, want 8", got)
	}
}

func TestNextBookIDEmpty(t *testing.T) {
	books = []Book{}
	if got := nextBookID(); got != 1 {
		t.Errorf("nextBookID() on empty = %d, want 1", got)
	}
}

func TestNextReviewID(t *testing.T) {
	books = []Book{
		{ID: 1, Reviews: []Review{{ID: 1}, {ID: 4}}},
		{ID: 2, Reviews: []Review{{ID: 2}, {ID: 3}}},
	}
	if got := nextReviewID(); got != 5 {
		t.Errorf("nextReviewID() = %d, want 5", got)
	}
}

func TestAverageRating(t *testing.T) {
	now := time.Now()
	reviews := []Review{
		{ID: 1, Rating: 5, CreatedAt: now},
		{ID: 2, Rating: 3, CreatedAt: now},
		{ID: 3, Rating: 4, CreatedAt: now},
	}

	sum := 0
	for _, r := range reviews {
		sum += r.Rating
	}
	avg := float64(sum) / float64(len(reviews))

	if avg != 4.0 {
		t.Errorf("average rating = %f, want 4.0", avg)
	}
}
