package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Image struct {
	Title   string `json:"title"`
	AltText string `json:"alt_text"`
	URL     string `json:"url"`
}

func main() {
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

	http.HandleFunc("/images.json", func(w http.ResponseWriter, r *http.Request) {
		indentStr := r.URL.Query().Get("indent")
		indent := 0
		if indentStr != "" {
			var err error
			indent, err = strconv.Atoi(indentStr)
			if err != nil {
				indent = 0
				if err != nil {
					indent = 0
				}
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
