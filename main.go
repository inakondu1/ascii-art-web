package main

import (
	"html/template"
	"net/http"
	"os"
	"strings"
)

var tmpl = template.Must(template.ParseFiles("template/index.html"))

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		tmpl.Execute(w, nil)
	})

	http.HandleFunc("/ascii-art", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Bad Method", 405)
			return
		}

		txt, bnr := r.FormValue("text"), r.FormValue("banner")
		if txt == "" || (bnr != "standard" && bnr != "shadow" && bnr != "thinkertoy") {
			http.Error(w, "Bad Request", 400)
			return
		}

		res, err := generateASCII(txt, bnr)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		tmpl.Execute(w, map[string]interface{}{"Result": template.HTML(res)})
	})

	http.ListenAndServe(":8080", nil)
}

func generateASCII(text, banner string) (string, error) {
	data, err := os.ReadFile(banner + ".txt")
	if err != nil {
		return "", err
	}

	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	inputs := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var sb strings.Builder

	for _, word := range inputs {
		if word == "" {
			sb.WriteByte('\n')
			continue
		}

		for row := 0; row < 8; row++ {
			for i := 0; i < len(word); i++ {
				idx := (int(word[i])-32)*9 + 1 + row
				if idx < len(lines) {
					sb.WriteString(lines[idx])
				}
			}
			sb.WriteByte('\n')
		}
	}
	return sb.String(), nil
}
