package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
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

func fetchImages(conn *pgx.Conn) ([]Image, error) {
	rows, err := conn.Query(context.Background(), "SELECT title, url, alt_text FROM public.images")

	if err != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", err)
		os.Exit(1)
	}

	defer rows.Close()

	images := []Image{}

	for rows.Next() {
		var title, url, altText string
		err = rows.Scan(&title, &url, &altText)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		images = append(images, Image{Title: title, AltText: altText, URL: url})

	}

	return images, nil
}

func addImage(conn *pgx.Conn, r *http.Request) (*Image, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, fmt.Errorf("could not read request body: [%w]", err)
	}

	var image Image
	err = json.Unmarshal(body, &image)
	if err != nil {
		return nil, fmt.Errorf("could not parse request body: [%w]", err)
	}

	_, err = conn.Exec(context.Background(), "INSERT INTO public.images(title, url, alt_text) VALUES ($1, $2, $3)", image.Title, image.URL, image.AltText)

	if err != nil {
		return nil, fmt.Errorf("could not insert image: [%w]", err)
	}

	return &image, nil
}

func marshalWithIndent(data any, indentStr string) ([]byte, error) {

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
		b, err = json.MarshalIndent(data, "", strings.Repeat(" ", indent))
	} else {
		b, err = json.Marshal(data)
	}

	if err != nil {
		return nil, fmt.Errorf("could not marshal data: [%w]", err)
	}

	return b, nil
}

func main() {
	if os.Getenv("DATABASE_URL") == "" {
		fmt.Fprintf(os.Stderr, "DATABASE_URL is not set\n")
		os.Exit(1)
	}
	conn, err := pgx.Connect(context.Background(), os.Getenv("DATABASE_URL"))

	if err != nil {
		fmt.Fprintf(os.Stderr, "unable to connect to database: %v\n", err)
		os.Exit(1)
	}

	defer conn.Close(context.Background())

	http.HandleFunc("/images.json", func(w http.ResponseWriter, r *http.Request) {
		indentStr := r.URL.Query().Get("indent")

		var res []byte
		var resErr error

		if r.Method == "POST" {
			image, err := addImage(conn, r)
			if err != nil {
				fmt.Fprintln(os.Stderr, err.Error())
				http.Error(w, "Something went wrong", http.StatusInternalServerError)
				return
			}
			res, resErr = marshalWithIndent(image, indentStr)
		} else {
			images, err := fetchImages(conn)
			if err != nil {
				fmt.Fprintln(os.Stderr, err.Error())
				http.Error(w, "Something went wrong", http.StatusInternalServerError)
			}

			res, resErr = marshalWithIndent(images, indentStr)
		}

		if resErr != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			http.Error(w, "Something went wrong", http.StatusInternalServerError)
		}

		w.Header().Add("Content-Type", "application/json")
		w.Write(res)
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
