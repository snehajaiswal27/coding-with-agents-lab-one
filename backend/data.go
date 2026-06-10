package main

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

type Review struct {
	ID        int       `json:"id"`
	BookID    int       `json:"book_id"`
	Rating    int       `json:"rating"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

type Book struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	Genre     string    `json:"genre"`
	CoverURL  string    `json:"cover_url"`
	CreatedAt time.Time `json:"created_at"`
	Reviews   []Review  `json:"reviews"`
}

var (
	books []Book
	mu    sync.Mutex
)

const dataFile = "data.json"

func loadData() error {
	f, err := os.ReadFile(dataFile)
	if err != nil {
		if os.IsNotExist(err) {
			books = []Book{}
			return nil
		}
		return err
	}
	return json.Unmarshal(f, &books)
}

func saveData() error {
	f, err := json.MarshalIndent(books, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataFile, f, 0644)
}

func findBook(id int) *Book {
	for i := range books {
		if books[i].ID == id {
			return &books[i]
		}
	}
	return nil
}

func nextBookID() int {
	max := 0
	for _, b := range books {
		if b.ID > max {
			max = b.ID
		}
	}
	return max + 1
}

func nextReviewID() int {
	max := 0
	for _, b := range books {
		for _, r := range b.Reviews {
			if r.ID > max {
				max = r.ID
			}
		}
	}
	return max + 1
}
