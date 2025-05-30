package server

import (
	"net/http"
)

func MakeErrorResponse(w http.ResponseWriter, err error, statusCode int) {
	_ = err

	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(statusCode)
}
