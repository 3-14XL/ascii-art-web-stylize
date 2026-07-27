package handlers

import (
	"fmt"
	"html/template"
	"net/http"

	art "asciiart-web/ascii"
)

// renderError serves a custom error page with the given status code.
func renderError(w http.ResponseWriter, status int) {
	w.WriteHeader(status)

	var page string
	switch status {
	case http.StatusBadRequest:
		page = "./web/client/templates/400.html"
	case http.StatusNotFound:
		page = "./web/client/templates/404.html"
	case http.StatusMethodNotAllowed:
		page = "./web/client/templates/405.html"
	default:
		page = "./web/client/templates/500.html"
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

	tmpl, err := template.ParseFiles("./web/client/templates/index.html")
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
	if r.Method != http.MethodPost {
		renderError(w, http.StatusMethodNotAllowed)
		return
	}

	// Parse form
	err := r.ParseForm()
	if err != nil {
		renderError(w, http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	// Validate input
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

	// Generate ASCII art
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
	tmpl, err := template.ParseFiles("./web/client/templates/result.html")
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
