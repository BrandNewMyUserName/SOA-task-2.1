package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"
)

type TemplateData struct {
	StringMap map[string]string
	IntMap    map[string]int
	Data      map[string]interface{}
	Error     string
	Flash     string
	Now       time.Time
}

type Student struct {
	Name    string
	Group   string
	Lab     string
	Grade   int
	Status  string
}

var students = []Student{
	{"Коваленко Олег", "ІТ-21", "Лаб. №1 — Вступ до Go", 95, "Зараховано"},
	{"Мельник Аліна", "ІТ-21", "Лаб. №2 — Веб-сервіси", 88, "Зараховано"},
	{"Бондар Іван", "ІТ-22", "Лаб. №1 — Вступ до Go", 72, "Зараховано"},
	{"Шевченко Марія", "ІТ-22", "Лаб. №2 — Веб-сервіси", 60, "Зараховано"},
	{"Ткаченко Дмитро", "ІТ-21", "Лаб. №3 — Шаблони", 91, "Зараховано"},
	{"Кравченко Юлія", "ІТ-22", "Лаб. №3 — Шаблони", 45, "Не зараховано"},
	{"Лисенко Артем", "ІТ-23", "Лаб. №1 — Вступ до Go", 80, "Зараховано"},
	{"Павленко Софія", "ІТ-23", "Лаб. №2 — Веб-сервіси", 55, "Не зараховано"},
	{"Гриценко Назар", "ІТ-23", "Лаб. №3 — Шаблони", 97, "Зараховано"},
	{"Романенко Вікторія", "ІТ-21", "Лаб. №3 — Шаблони", 83, "Зараховано"},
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

	http.HandleFunc("/students", func(w http.ResponseWriter, r *http.Request) {
		groupFilter := strings.TrimSpace(r.URL.Query().Get("group"))

		filtered := []Student{}
		for _, s := range students {
			if groupFilter == "" || strings.EqualFold(s.Group, groupFilter) {
				filtered = append(filtered, s)
			}
		}

		groups := uniqueGroups(students)

		td := &TemplateData{
			Now: time.Now(),
			StringMap: map[string]string{
				"group_filter": groupFilter,
			},
			Data: map[string]interface{}{
				"students": filtered,
				"groups":   groups,
			},
		}
		render(w, "students.page.gohtml", td)
	})

	fmt.Println("Starting front end service on port 8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Panic(err)
	}
}

func uniqueGroups(ss []Student) []string {
	seen := map[string]bool{}
	result := []string{}
	for _, s := range ss {
		if !seen[s.Group] {
			seen[s.Group] = true
			result = append(result, s.Group)
		}
	}
	return result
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

	funcMap := template.FuncMap{
		"inc": func(i int) int { return i + 1 },
	}

	tmpl, err := template.New("").Funcs(funcMap).ParseFiles(templateSlice...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if err = tmpl.ExecuteTemplate(w, "base.layout.gohtml", td); err != nil {
		log.Println("Template error:", err)
	}
}
