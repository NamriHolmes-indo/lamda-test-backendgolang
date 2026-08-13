package umume

import (
	"encoding/json"
	"net/http"
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type Meta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

type envelope struct {
	Status  int          `json:"status"`
	Message string       `json:"message"`
	Data    any          `json:"data,omitempty"`
	Meta    *Meta        `json:"meta,omitempty"`
	Errors  []FieldError `json:"errors,omitempty"`
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func OK(w http.ResponseWriter, status int, message string, data any, meta *Meta) {
	WriteJSON(w, status, envelope{Status: status, Message: message, Data: data, Meta: meta})
}

func NoContent(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }

func Fail(w http.ResponseWriter, err error, fields ...FieldError) {
	status := StatusCode(err)
	msg := err.Error()
	if status == 500 {
		msg = "terjadi kesalahan internal" // jangan leak detail internal
	}
	WriteJSON(w, status, envelope{Status: status, Message: msg, Errors: fields})
}