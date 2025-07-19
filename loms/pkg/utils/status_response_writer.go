package utils

import "net/http"

type StatusResponseWriter struct {
	http.ResponseWriter
	status        int
	headerWritten bool
}

func NewStatusResponseWriter(w http.ResponseWriter) *StatusResponseWriter {
	return &StatusResponseWriter{ResponseWriter: w, status: http.StatusOK}
}

func (w *StatusResponseWriter) WriteHeader(code int) {
	if w.headerWritten {
		return
	}
	w.status = code
	w.ResponseWriter.WriteHeader(code)
	w.headerWritten = true
}

func (w *StatusResponseWriter) Status() int {
	return w.status
}
