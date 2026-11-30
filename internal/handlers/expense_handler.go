package handlers

import (
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"expenses/internal/models"
	"expenses/internal/repository"
)

type ExpenseHandler struct {
	expenses   *repository.ExpenseRepository
	categories *repository.CategoryRepository
	errorHandler *ErrorHandler
	indexTmpl  *template.Template
	addTmpl    *template.Template
	editTmpl   *template.Template
	statsTmpl  *template.Template
}

func NewExpenseHandler(
	expenses *repository.ExpenseRepository,
	categories *repository.CategoryRepository,
	errorHandler *ErrorHandler,
) *ExpenseHandler {
	layout := filepath.Join("web", "templates", "layout.html")
	index := filepath.Join("web", "templates", "index.html")
	add := filepath.Join("web", "templates", "add.html")
	edit := filepath.Join("web", "templates", "edit.html")
	stats := filepath.Join("web", "templates", "stats.html")

	return &ExpenseHandler{
		expenses:     expenses,
		categories:   categories,
		errorHandler: errorHandler,
		indexTmpl:    template.Must(template.ParseFiles(layout, index)),
		addTmpl:      template.Must(template.ParseFiles(layout, add)),
		editTmpl:     template.Must(template.ParseFiles(layout, edit)),
		statsTmpl:    template.Must(template.ParseFiles(layout, stats)),
	}
}

func (h *ExpenseHandler) ListPage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	filter := parseFilter(r)

	expenses, err := h.expenses.GetAll(userID, filter)
	if err != nil {
		log.Printf("GetAll: %v", err)
		http.Error(w, "Внутренняя ошибка", http.StatusInternalServerError)
		return
	}

	cats, err := h.categories.GetAll()
	if err != nil {
		log.Printf("CategoryRepo.GetAll: %v", err)
		http.Error(w, "Внутренняя ошибка", http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"Title":            "Список трат",
		"Expenses":         expenses,
		"Categories":       cats,
		"SelectedCategory": filter.CategoryID,
		"From":             r.URL.Query().Get("from"),
		"To":               r.URL.Query().Get("to"),
	}
	if err := h.indexTmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("index template: %v", err)
	}
}

func (h *ExpenseHandler) NewExpensePage(w http.ResponseWriter, r *http.Request) {
	cats, err := h.categories.GetAll()
	if err != nil {
		log.Printf("CategoryRepo.GetAll: %v", err)
		http.Error(w, "Внутренняя ошибка", http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"Title":      "Добавить трату",
		"Action":     "/expenses",
		"Categories": cats,
		"CategoryID": int64(0),
	}
	if err := h.addTmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("add template: %v", err)
	}
}

func (h *ExpenseHandler) CreateExpense(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	amountStr := r.FormValue("amount")
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil || amount <= 0 {
		h.renderAddForm(w, r, amountStr, r.FormValue("description"), r.FormValue("date"), r.FormValue("category_id"), "Сумма должна быть положительным числом.")
		return
	}

	description := r.FormValue("description")
	if description == "" {
		h.renderAddForm(w, r, amountStr, description, r.FormValue("date"), r.FormValue("category_id"), "Описание не может быть пустым.")
		return
	}

	dateStr := r.FormValue("date")
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		h.renderAddForm(w, r, amountStr, description, dateStr, r.FormValue("category_id"), "Некорректная дата.")
		return
	}

	var categoryID int64
	if catStr := r.FormValue("category_id"); catStr != "" {
		categoryID, _ = strconv.ParseInt(catStr, 10, 64)
	}

	_, err = h.expenses.Create(userID, &models.Expense{
		Amount:      amount,
		Description: description,
		Date:        date,
		CategoryID:  categoryID,
	})
	if err != nil {
		log.Printf("Create: %v", err)
		h.renderAddForm(w, r, amountStr, description, dateStr, r.FormValue("category_id"), "Не удалось сохранить трату.")
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *ExpenseHandler) EditPage(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	exp, err := h.expenses.GetByID(userID, id)
	if errors.Is(err, repository.ErrNotFound) {
		h.errorHandler.NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("GetByID: %v", err)
		http.Error(w, "Внутренняя ошибка", http.StatusInternalServerError)
		return
	}

	cats, err := h.categories.GetAll()
	if err != nil {
		log.Printf("CategoryRepo.GetAll: %v", err)
		http.Error(w, "Внутренняя ошибка", http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"Title":       "Редактировать трату",
		"Action":      "/expenses/update",
		"ID":          exp.ID,
		"Amount":      exp.Amount,
		"Description": exp.Description,
		"Date":        exp.Date.Format("2006-01-02"),
		"Categories":  cats,
		"CategoryID":  exp.CategoryID,
	}
	if err := h.editTmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("edit template: %v", err)
	}
}

func (h *ExpenseHandler) UpdateExpense(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	amountStr := r.FormValue("amount")
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil || amount <= 0 {
		h.renderEditForm(w, r, id, amountStr, r.FormValue("description"), r.FormValue("date"), r.FormValue("category_id"), "Сумма должна быть положительным числом.")
		return
	}

	description := r.FormValue("description")
	if description == "" {
		h.renderEditForm(w, r, id, amountStr, description, r.FormValue("date"), r.FormValue("category_id"), "Описание не может быть пустым.")
		return
	}

	dateStr := r.FormValue("date")
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		h.renderEditForm(w, r, id, amountStr, description, dateStr, r.FormValue("category_id"), "Некорректная дата.")
		return
	}

	var categoryID int64
	if catStr := r.FormValue("category_id"); catStr != "" {
		categoryID, _ = strconv.ParseInt(catStr, 10, 64)
	}

	err = h.expenses.Update(userID, &models.Expense{
		ID:          id,
		Amount:      amount,
		Description: description,
		Date:        date,
		CategoryID:  categoryID,
	})
	if errors.Is(err, repository.ErrNotFound) {
		h.errorHandler.NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("Update: %v", err)
		h.renderEditForm(w, r, id, amountStr, description, dateStr, r.FormValue("category_id"), "Не удалось обновить трату.")
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *ExpenseHandler) DeleteExpense(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	err = h.expenses.Delete(userID, id)
	if errors.Is(err, repository.ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("Delete: %v", err)
		http.Error(w, "Внутренняя ошибка", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func parseFilter(r *http.Request) repository.ExpenseFilter {
	var f repository.ExpenseFilter

	if cat := r.URL.Query().Get("category"); cat != "" {
		if id, err := strconv.ParseInt(cat, 10, 64); err == nil {
			f.CategoryID = id
		}
	}
	if from := r.URL.Query().Get("from"); from != "" {
		if t, err := time.Parse("2006-01-02", from); err == nil {
			f.From = &t
		}
	}
	if to := r.URL.Query().Get("to"); to != "" {
		if t, err := time.Parse("2006-01-02", to); err == nil {
			f.To = &t
		}
	}
	return f
}

func (h *ExpenseHandler) renderAddForm(w http.ResponseWriter, r *http.Request, amount, description, date, categoryID, errMsg string) {
	cats, err := h.categories.GetAll()
	if err != nil {
		log.Printf("CategoryRepo.GetAll: %v", err)
		http.Error(w, "Внутренняя ошибка", http.StatusInternalServerError)
		return
	}

	var catID int64
	if cid, err := strconv.ParseInt(categoryID, 10, 64); err == nil {
		catID = cid
	}

	data := map[string]any{
		"Title":      "Добавить трату",
		"Action":     "/expenses",
		"Categories": cats,
		"CategoryID": catID,
		"Amount":     amount,
		"Description": description,
		"Date":       date,
		"Error":      errMsg,
	}
	if err := h.addTmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("add template: %v", err)
	}
}

func (h *ExpenseHandler) renderEditForm(w http.ResponseWriter, r *http.Request, id int64, amount, description, date, categoryID, errMsg string) {
	cats, err := h.categories.GetAll()
	if err != nil {
		log.Printf("CategoryRepo.GetAll: %v", err)
		http.Error(w, "Внутренняя ошибка", http.StatusInternalServerError)
		return
	}

	var catID int64
	if cid, err := strconv.ParseInt(categoryID, 10, 64); err == nil {
		catID = cid
	}

	data := map[string]any{
		"Title":       "Редактировать трату",
		"Action":      "/expenses/update",
		"ID":          id,
		"Categories":  cats,
		"CategoryID":  catID,
		"Amount":      amount,
		"Description": description,
		"Date":        date,
		"Error":       errMsg,
	}
	if err := h.editTmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("edit template: %v", err)
	}
}

// StatsPage — HTML-страница статистики трат.
func (h *ExpenseHandler) StatsPage(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	_ = userID

	data := map[string]any{
		"Title": "Статистика трат",
	}
	if err := h.statsTmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Printf("stats template: %v", err)
	}
}

// StatsByCategory — JSON-эндпоинт: сумма трат по категориям за период.
// Query-параметры: from (YYYY-MM-DD), to (YYYY-MM-DD) — опционально.
func (h *ExpenseHandler) StatsByCategory(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var from, to *time.Time
	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		if t, err := time.Parse("2006-01-02", fromStr); err == nil {
			from = &t
		}
	}
	if toStr := r.URL.Query().Get("to"); toStr != "" {
		if t, err := time.Parse("2006-01-02", toStr); err == nil {
			to = &t
		}
	}

	stats, err := h.expenses.GetStatsByCategory(userID, from, to)
	if err != nil {
		log.Printf("GetStatsByCategory: %v", err)
		http.Error(w, "Внутренняя ошибка", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		log.Printf("json encode by-category: %v", err)
	}
}

// StatsByMonth — JSON-эндпоинт: сумма трат по месяцам за год.
// Query-параметр: year (например, 2025) — опционально, по умолчанию текущий год.
func (h *ExpenseHandler) StatsByMonth(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	year := time.Now().Year()
	if yearStr := r.URL.Query().Get("year"); yearStr != "" {
		if y, err := strconv.Atoi(yearStr); err == nil {
			year = y
		}
	}

	stats, err := h.expenses.GetStatsByMonth(userID, year)
	if err != nil {
		log.Printf("GetStatsByMonth: %v", err)
		http.Error(w, "Внутренняя ошибка", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(stats); err != nil {
		log.Printf("json encode by-month: %v", err)
	}
}
