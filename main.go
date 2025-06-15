package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
)

type Image struct {
	Title   string `json:"title"`
	AltText string `json:"alt_text"`
	URL     string `json:"url"`
}

func main() {
	// urlExample := "postgres://username:password@localhost:5432/database_name"
	if os.Getenv("DATABASE_URL") == "" {
		fmt.Fprintf(os.Stderr, "DATABASE_URL is not set\n")
		os.Exit(1)
	}
	conn, err := pgx.Connect(context.Background(), os.Getenv("DATABASE_URL"))

	if err != nil {
		fmt.Fprintf(os.Stderr, "unable to connect to database: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Connected!")
	rows, err := conn.Query(context.Background(), "SELECT title, url, alt_text FROM public.images")

	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}

	defer rows.Close()

	images := []Image{
		{
			Title:   "Sunset",
			AltText: "Clouds at sunset",
			URL:     "https://images.unsplash.com/photo-1506815444479-bfdb1e96c566?ixlib=rb-1.2.1&ixid=MnwxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8&auto=format&fit=crop&w=1000&q=80",
		},
		{
			Title:   "Mountain",
			AltText: "A mountain at sunset",
			URL:     "https://images.unsplash.com/photo-1540979388789-6cee28a1cdc9?ixlib=rb-1.2.1&ixid=MnwxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8&auto=format&fit=crop&w=1000&q=80",
		},
	}

	for rows.Next() {
		var title, url, altText string
		err = rows.Scan(&title, &url, &altText)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to scan row: %v\n", err)
			continue
		}
		images = append(images, Image{Title: title, AltText: altText, URL: url})

	}

	for _, img := range images {
		fmt.Printf("Title: %s\nURL: %s\nAlt Text: %s\n\n", img.Title, img.URL, img.AltText)
	}

	defer conn.Close(context.Background())

	http.HandleFunc("/images.json", func(w http.ResponseWriter, r *http.Request) {
		indentStr := r.URL.Query().Get("indent")
		indent := 0
		if indentStr != "" {
			var err error
			indent, err = strconv.Atoi(indentStr)
			if err != nil {
				indent = 0
			}
		}

		var b []byte
		var err error
		if indent > 0 {
			b, err = json.MarshalIndent(images, "", strings.Repeat(" ", indent))
		} else {
			b, err = json.Marshal(images)
		}

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Add("Content-Type", "application/json")
		w.Write(b)
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
