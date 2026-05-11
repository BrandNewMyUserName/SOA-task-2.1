package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

type TemplateData struct {
	StringMap map[string]string
	IntMap    map[string]int
	Data      map[string]interface{}
	Error     string
	Flash     string
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		render(w, "test.page.gohtml", nil)
	})

	http.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		render(w, "about.page.gohtml", nil)
	})

	http.HandleFunc("/form", func(w http.ResponseWriter, r *http.Request) {
		render(w, "form.page.gohtml", nil)
	})

	http.HandleFunc("/submit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Метод не підтримується", http.StatusMethodNotAllowed)
			return
		}

		labAmount := r.FormValue("lab_amount")

		td := &TemplateData{
			StringMap: map[string]string{
				"lab_amount": labAmount,
			},
		}

		render(w, "confirm.page.gohtml", td)
	})

	fmt.Println("Starting front end service on port 8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Panic(err)
	}
}

func render(w http.ResponseWriter, t string, td *TemplateData) {
	partials := []string{
		"./cmd/web/templates/base.layout.gohtml",
		"./cmd/web/templates/header.partial.gohtml",
		"./cmd/web/templates/footer.partial.gohtml",
	}

	templateSlice := append([]string{
		fmt.Sprintf("./cmd/web/templates/%s", t),
	}, partials...)

	tmpl, err := template.ParseFiles(templateSlice...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err = tmpl.ExecuteTemplate(w, "base.layout.gohtml", td); err != nil {
		log.Println("Template error:", err)
	}
}
