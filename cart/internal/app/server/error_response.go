package server

import (
	"net/http"
)

func MakeErrorResponse(w http.ResponseWriter, err error, statusCode int) {
	//type ErrorMessage struct {
	//	Message string
	//}
	_ = err

	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	//errResponse := &ErrorMessage{Message: err.Error()}
	//if errE := json.NewEncoder(w).Encode(errResponse); errE != nil {
	//	fmt.Println(errE)
	//	return
	//}
}
