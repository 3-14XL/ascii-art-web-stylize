package main

import (
	"fmt"
	"log"
	"net/http"

	handlers "asciiart-web/web/server/handlers"
)

func main() {
	// Static files
	http.Handle("/statics/", http.StripPrefix("/statics/", http.FileServer(http.Dir("./web/client/statics/"))))
	http.Handle("/images/", http.FileServer(http.Dir("./web/client/statics/")))

	// Routes
	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/result", handlers.AsciiArtHandler)

	// Start server
	fmt.Println("Server starting on http://localhost:8080\nStatus: 200")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
