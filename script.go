package main

import (
	"fmt"
	"net/http"
	"strconv"
)

var count = 0

func home(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func increment(w http.ResponseWriter, r *http.Request) {
	count++
	fmt.Fprint(w, strconv.Itoa(count))
}

func decrement(w http.ResponseWriter, r *http.Request) {
	if count > 0 {
		count--
	}

	fmt.Fprint(w, strconv.Itoa(count))
}

func getCount(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, strconv.Itoa(count))
}

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/increment", increment)
	http.HandleFunc("/decrement", decrement)
	http.HandleFunc("/count", getCount)

	fmt.Println("Server running on http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}