package server

import (
	"net/http"
	"route256/cart/pkg/utils"
)

func MakeResponse(w http.ResponseWriter, err error, statusCode int) {
	_ = err

	w.WriteHeader(statusCode)
	if sw, ok := w.(*utils.StatusResponseWriter); ok {
		sw.WriteHeader(statusCode)
	} else {
		w.WriteHeader(statusCode)
	}

	w.Header().Set("Content-Type", "application/json")
}
