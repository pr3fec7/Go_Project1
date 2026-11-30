package middleware

import (
	"log"
	"net/http"
)

// RecoveryMiddleware перехватывает панику в обработчиках и возвращает страницу 500
// вместо падения всего сервера.
type RecoveryMiddleware struct {
	errorHandler func(w http.ResponseWriter, r *http.Request)
}

func NewRecoveryMiddleware(errorHandler func(w http.ResponseWriter, r *http.Request)) *RecoveryMiddleware {
	return &RecoveryMiddleware{errorHandler: errorHandler}
}

// Recovery оборачивает обработчик и перехватывает панику, выполняя errorHandler.
func (m *RecoveryMiddleware) Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic recovered: %v", err)
				if m.errorHandler != nil {
					m.errorHandler(w, r)
				} else {
					http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
				}
			}
		}()
		next.ServeHTTP(w, r)
	})
}