package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
)

type Quote struct {
	Id     int    `json:"id"`
	Quote  string `json:"quote"`
	Author string `json:"author"`
}

func main() {
	args := os.Args

	if len(args) < 2 {
		fmt.Println("Usage: ./main.go <url>")
		fmt.Println("There should be only one URL argument supplied.")
		os.Exit(1)
	}

	fmt.Println("Validating input URL.")
	if _, err := url.ParseRequestURI(args[1]); err != nil {
		fmt.Printf("URL is in invalid format: %s\n", err)
		os.Exit(1)
	}

	fmt.Printf("Input URL : %v is valid.\n", args[1])

	response, err := http.Get(args[1])

	if err != nil {
		log.Fatal(err)
	}

	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("HTTP Status Code : %d\n", response.StatusCode)
	fmt.Printf("Body : %s\n", body)

	if response.StatusCode != 200 {
		fmt.Printf("Invalid output (HTTP Code %v): %s", response.StatusCode, body)
	}

	var quote Quote

	err = json.Unmarshal(body, &quote)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Json Parsed Successfully:\nId: %v\nQuote: %v\nAuthor: %v\n", quote.Id, quote.Quote, quote.Author)

	os.Exit(0)

}
