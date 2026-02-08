package main 

import (
	"net/http"
	"time"
	"log"
)

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome to the Shapes API\n")) 
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Server is running\n"))
}

func about(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Antonio\n"))
}

func getTime(w http.ResponseWriter, r *http.Request) {
	currentTime := time.Now().Format(time.RFC1123) 
	w.Write([]byte(currentTime))
}

// Additional Route
func getQuote(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("There are no accidents. – Master Oogway\n"))
}

func main() {
	// Create our Router
	mux := http.NewServeMux()
	// Add Entries
	mux.HandleFunc("/", home)
	mux.HandleFunc("/health", health)
	mux.HandleFunc("/about", about)
	mux.HandleFunc("/time", getTime)
	mux.HandleFunc("/quote", getQuote)
	// Create a web server to listen to requests
	log.Print("Starting web server on port 4000...")
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}	