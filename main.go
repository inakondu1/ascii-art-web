package main

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"
)


type PageData struct {
	Result template.HTML
}

var tmpl *template.Template

func main() {
	
	var err error
	tmpl, err = template.ParseFiles("template/index.html")
	if err != nil {
		fmt.Printf("Error parsing templates: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Server starting on http://localhost:8080...")
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ascii-art", AsciiHandler)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Server failed to start: %v\n", err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if err := tmpl.Execute(w, nil); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
func AsciiHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not Allowed", http.StatusMethodNotAllowed)
		return
	}
	text := r.FormValue("text")
	banner := r.FormValue("banner")

	if text == "" || (banner != "standard" && banner != "shadow" && banner != "thinkertoy") {
		http.Error(w, "bad Request", http.StatusBadRequest)
		return
	}

	asciiResult, statusCode := generateASCII(text, banner)
	if statusCode != http.StatusOK {
		
		http.Error(w, fmt.Sprintf("Error in generateASCII. Status Code: %d", statusCode), statusCode)
		return
	}

	data := PageData{
		Result: template.HTML(asciiResult),
	}

	tmpl, err := template.ParseFiles("template/index.html")
	if err != nil {
		
		http.Error(w, fmt.Sprintf("Template Error: %v", err), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, data)
}
func generateASCII(text, banner string) (string, int) {
	
	bannerFile := banner + ".txt"

	data, err := os.ReadFile(bannerFile)
	if err != nil {
		fmt.Printf("[DEBUG ERROR] Cannot read file %s: %v\n", bannerFile, err)
		return "", http.StatusInternalServerError
	}

	fileContent := strings.ReplaceAll(string(data), "\r\n", "\n")
	bannerLines := strings.Split(fileContent, "\n")
	inputLines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")

	var result strings.Builder

	for _, word := range inputLines {
		if word == "" {
			result.WriteByte('\n')
			continue
		}

		for row := 0; row < 8; row++ {
			for i := 0; i < len(word); i++ {
				char := word[i]

				if char < 32 || char > 126 {
					fmt.Printf("[DEBUG ERROR] Invalid character found: %q\n", char)
					return "", http.StatusBadRequest
				}

				startingLine := (int(char)-32)*9 + 1
				currentLineIndex := startingLine + row

				
				if currentLineIndex >= len(bannerLines) {
					fmt.Printf("[DEBUG ERROR] Index out of bounds! Tried to read line %d, but %s only has %d lines.\n",
						currentLineIndex, bannerFile, len(bannerLines))
					return "", http.StatusInternalServerError
				}

				result.WriteString(bannerLines[currentLineIndex])
			}
			result.WriteByte('\n')
		}
	}

	return result.String(), http.StatusOK
}
