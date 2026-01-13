# Go Quote Client

A small command-line client written in Go to fetch and parse a random quote from a public mock API.

This is a learning project I built while getting started with Go, mainly to understand HTTP requests, input validation, and JSON parsing.

---

## What it does

* Takes a URL as a command-line argument
* Validates the URL format
* Sends an HTTP GET request
* Reads and prints the response
* Parses the JSON into a Go struct and prints the fields

---

## Intended API endpoint

This client is currently meant to work with:

```
https://dummyjson.com/quotes/random
```

Example response:

```json
{
  "id": 62,
  "quote": "If you want to lift yourself up, lift up someone else.",
  "author": "Booker T. Washington"
}
```

API documentation:
[https://dummyjson.com/docs/quotes](https://dummyjson.com/docs/quotes)

---

## How to run

```bash
go run main.go https://dummyjson.com/quotes/random
```

Or after building:

```bash
go build
./main https://dummyjson.com/quotes/random
```

---

## Notes

* The quote is random on every request
* Error handling is basic and focused on learning
* Not intended to be production-ready
