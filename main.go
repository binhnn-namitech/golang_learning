package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func main() {
	log.Println("Hello Go")
	http.HandleFunc("/", helloHandler)
	log.Println("Starting server on :8080")
	http.ListenAndServe(":8080", nil)
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	} else if r.Method == http.MethodGet {
		fmt.Fprintf(w, "Hello Go")
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}

	response := map[string]string{
		"message": "Hello Go",
	}

	jsonResponse, err := json.Marshal(response)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonResponse)
}
