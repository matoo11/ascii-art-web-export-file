package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"

	"ascii-art-web/asciiart"
)

// Preloaded templates map
var templates = map[string]*template.Template{}

// Data structure for passing template data
type Data struct {
	Text   string // Text input from the user
	Result string // Resulting ASCII art
}

func init() {
	// Load templates when the application starts
	loadTemplates("home.html", "error.html")
}

func main() {
	// Set up route handlers
	http.HandleFunc("/", routeHandler)             // Handles requests to the root URL
	http.HandleFunc("/ascii-art", asciiArtHandler) // Handles ASCII art generation requests
	http.HandleFunc("/download", downloadHandler)  // Handles file download requests

	// Serve static files (like CSS) from the "style" directory
	http.Handle("/style/", http.StripPrefix("/style/", http.FileServer(http.Dir("style"))))

	log.Println("Starting server on http://localhost:8080")
	// Start the web server
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed:", err)
	}
}

// loadTemplates parses the template files and stores them in the templates map
func loadTemplates(files ...string) {
	for _, file := range files {
		tmpl, err := template.ParseFiles("templates/" + file)
		if err != nil {
			log.Fatalf("Error loading template %s: %v", file, err)
		}
		templates[file] = tmpl
	}
}

// routeHandler handles requests to the root URL
func routeHandler(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/":
		if r.Method == http.MethodGet {
			renderTemplate(w, "home.html", nil) // Render the home page
		} else {
			renderError(w, http.StatusMethodNotAllowed) // Method not allowed
		}
	default:
		renderError(w, http.StatusNotFound) // Page not found
	}
}

// asciiArtHandler handles ASCII art generation requests
func asciiArtHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		renderError(w, http.StatusMethodNotAllowed) // Method not allowed
		return
	}

	text := r.FormValue("text")   // Get the text input from the form
	style := r.FormValue("style") // Get the selected style

	if strings.TrimSpace(text) == "" || !asciiart.Validation(text) {
		renderError(w, http.StatusBadRequest) // Bad request if text is empty or invalid
		return
	}

	if style != "standard" && style != "thinkertoy" && style != "shadow" {
		renderError(w, http.StatusBadRequest) // Bad request if style is invalid
		return
	}

	// Load the banner and generate the ASCII art
	Lresult, err := asciiart.Load("banners/" + style + ".txt")
	if err != nil {
		renderError(w, http.StatusInternalServerError) // Server error if loading banner fails
		return
	}
	result := asciiart.GenerateAsciiArt(text, Lresult)

	// Store the result temporarily
	sessionResults[resultID] = result

	data := Data{
		Text:   text,
		Result: result,
	}

	renderTemplate(w, "home.html", data) // Render the home page with the result
}

// downloadHandler serves the ASCII art file for download
func downloadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		renderError(w, http.StatusMethodNotAllowed) // Method not allowed
		return
	}

	// Get the stored result
	result, error := sessionResults[resultID]
	if !error {
		renderError(w, http.StatusNotFound) // Not found if result doesn't exist
		return
	}

	// Set headers to prompt file download
	w.Header().Set("Content-Disposition", "attachment; filename=output.txt")
	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Content-Length", strconv.Itoa(len(result)))
	w.WriteHeader(http.StatusOK)

	_, err := w.Write([]byte(result))
	if err != nil {
		renderError(w, http.StatusInternalServerError) // Server error if writing fails
	}
}

// renderTemplate renders a template with the given data
func renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	t, ok := templates[tmpl]
	if !ok {
		renderError(w, http.StatusInternalServerError) // Server error if template not found
		return
	}

	if err := t.Execute(w, data); err != nil {
		renderError(w, http.StatusInternalServerError) // Server error if rendering fails
	}
}

// renderError renders an error page with the given status code
func renderError(w http.ResponseWriter, status int) {
	data := struct {
		Status  int
		Message string
	}{
		Status:  status,
		Message: http.StatusText(status),
	}
	w.WriteHeader(status)
	renderTemplate(w, "error.html", data)
}

// In-memory store for session results
var (
	sessionResults = make(map[string]string)
	resultID       = "latest" // For simplicity, using a fixed ID
)
