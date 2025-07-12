package server

import (
	"net/http"
)

func MakeErrorResponse(w http.ResponseWriter, err error, statusCode int) {
	_ = err

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
}
