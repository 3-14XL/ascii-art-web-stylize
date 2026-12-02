package main

import (
	"fmt"
	"log"
	"net/http"

	handlers "asciiart-web/server/handlers"
)

func main() {
	// Static files
	/*	http.Handle("/statics/", http.FileServer(http.Dir("./client/statics/")))
		http.Handle("/images/", http.FileServer(http.Dir("./client/statics/")))*/

	// Routes
	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/result", handlers.AsciiArtHandler)
	http.HandleFunc("/statics/", handlers.StaticHandler)
	http.HandleFunc("/statics/images/", handlers.StaticImageHandler)

	// Start server
	fmt.Println("Server starting on http://localhost:8080\nStatus: 200")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

