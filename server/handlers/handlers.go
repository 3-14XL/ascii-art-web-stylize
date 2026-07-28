package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"

	art "asciiart-web/server/ascii"
)

// renderError serves a custom error page with the given status code.
func renderError(w http.ResponseWriter, status int) {
	w.WriteHeader(status)

	var page string
	switch status {
	case http.StatusBadRequest:
		page = "./client/templates/400.html"
	case http.StatusForbidden:
		page = "./client/templates/403.html"
	case http.StatusNotFound:
		page = "./client/templates/404.html"
	case http.StatusMethodNotAllowed:
		page = "./client/templates/405.html"
	default:
		page = "./client/templates/500.html"
	}

	tmpl, err := template.ParseFiles(page)
	if err != nil {
		http.Error(w, http.StatusText(status), status)
		return
	}
	tmpl.Execute(w, nil)
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	// Error 404
	if r.URL.Path != "/" {
		renderError(w, http.StatusNotFound)
		return
	}

	// Error 500
	tmpl, err := template.ParseFiles("./client/templates/index.html")
	if err != nil {
		renderError(w, http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, nil)
	if err != nil {
		fmt.Println(err)
		renderError(w, http.StatusInternalServerError)
		return
	}
}

func AsciiArtHandler(w http.ResponseWriter, r *http.Request) {
	// Error 405
	if r.Method != http.MethodPost {
		renderError(w, http.StatusMethodNotAllowed)
		return
	}

	// Error 400 - Parse form
	err := r.ParseForm()
	if err != nil {
		renderError(w, http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// Error 400 - Validate input
	if text == "" || banner == "" {
		renderError(w, http.StatusBadRequest)
		return
	}

	// Validate banner
	validBanners := map[string]bool{
		"standard":   true,
		"shadow":     true,
		"thinkertoy": true,
	}

	if !validBanners[banner] {
		renderError(w, http.StatusBadRequest)
		return
	}

	// Error 500 - Generate ASCII art
	result, err := art.GenerateAsciiArt(text, banner)
	if err != nil {
		renderError(w, http.StatusInternalServerError)
		return
	}

	// Prepare data for template
	data := struct {
		Text   string
		Banner string
		Result string
	}{
		Text:   text,
		Banner: banner,
		Result: result,
	}

	// Result
	tmpl, err := template.ParseFiles("./client/templates/result.html")

	// Error 500
	if err != nil {
		renderError(w, http.StatusInternalServerError)
		return
	}
	err = tmpl.Execute(w, data)
	if err != nil {
		renderError(w, http.StatusInternalServerError)
		return
	}
}

func StaticHandler(w http.ResponseWriter, r *http.Request) {
	// Get the full path to the file
	fullPath := r.URL.Path

	//	forbiddenFile := []string{"<filename>"}

	splitFilePath := strings.Split(fullPath, "/")
	fileName := splitFilePath[len(splitFilePath)-1]

	finalPath := "./client/statics/"
	finalPath += fileName

	/*	for _, forbFile := range forbiddenFile {
			if forbFile == fileName {
				renderError(w, http.StatusForbidden)
				return
			}
		}
	*/
	if _, err := os.Stat(finalPath); os.IsNotExist(err) || fileName == "" {
		renderError(w, http.StatusNotFound)
		return
	}

	http.ServeFile(w, r, finalPath)
}

func StaticImageHandler(w http.ResponseWriter, r *http.Request) {
	// Get the full path to the file
	fullPath := r.URL.Path

	splitFilePath := strings.Split(fullPath, "/")
	fileName := splitFilePath[len(splitFilePath)-1]

	finalPath := "./client/statics/images/"
	finalPath += fileName

	if _, err := os.Stat(finalPath); os.IsNotExist(err) || fileName == "" {
		renderError(w, http.StatusNotFound)
		return
	}

	http.ServeFile(w, r, finalPath)
}
