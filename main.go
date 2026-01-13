package main

import (
	"fmt"
	"net/url"
	"os"
)

func main() {
	args := os.Args

	if len(args) < 2 {
		fmt.Println("Usage: ./main.go <url>")
		fmt.Println("There should be only one URL argument supplied.")
		os.Exit(1)
	} else {
		fmt.Printf("Hitting url endpoint: %v\n", args[1])
		//checking if url is valid
		if _, err := url.ParseRequestURI(args[1]); err != nil {
			fmt.Printf("URL is in invalid format: %s\n", err)
			os.Exit(1)
		}

		fmt.Printf("URL : %v is valid", args[1])
		os.Exit(0)

	}

}
