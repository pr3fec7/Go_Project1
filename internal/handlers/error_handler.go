package handlers

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

// ErrorHandler предоставляет кастомные страницы для ошибок 404 и 500.
type ErrorHandler struct {
	notFoundTmpl    *template.Template
	serverErrorTmpl *template.Template
}

func NewErrorHandler() *ErrorHandler {
	layout := filepath.Join("web", "templates", "layout.html")
	return &ErrorHandler{
		notFoundTmpl:    template.Must(template.ParseFiles(layout, filepath.Join("web", "templates", "404.html"))),
		serverErrorTmpl: template.Must(template.ParseFiles(layout, filepath.Join("web", "templates", "500.html"))),
	}
}

// NotFound отображает кастомную страницу 404.
func (h *ErrorHandler) NotFound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	data := map[string]any{
		"Title": "Страница не найдена",
	}
	if err := h.notFoundTmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("404 template: %v", err)
		http.Error(w, "Страница не найдена", http.StatusNotFound)
	}
}

// InternalServerError отображает кастомную страницу 500.
func (h *ErrorHandler) InternalServerError(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusInternalServerError)
	data := map[string]any{
		"Title": "Внутренняя ошибка сервера",
	}
	if err := h.serverErrorTmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("500 template: %v", err)
		http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
	}
}