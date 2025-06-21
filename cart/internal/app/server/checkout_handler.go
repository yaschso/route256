package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	"strconv"
)

func (s *Server) CheckoutHandler(w http.ResponseWriter, r *http.Request) {

	userIDRaw := r.PathValue("user_id")
	userid, err := strconv.ParseUint(userIDRaw, 10, 64)
	if err != nil {
		MakeErrorResponse(w, err, http.StatusBadRequest)
		return
	}
	if userid <= 0 {
		MakeErrorResponse(w, errors.New("wrong userid"), http.StatusBadRequest)
		return
	}

	cart, err := s.cartService.GetCart(r.Context(), model.UserID(userid))

	if err != nil {
		MakeErrorResponse(w, err, http.StatusNotFound)
		return
	}
	if cart == nil || cart.Items == nil || len(cart.Items) == 0 {
		MakeErrorResponse(w, err, http.StatusNotFound)
		return
	}

	orderID, err := s.cartService.Checkout(r.Context(), *cart)
	if err != nil {
		MakeErrorResponse(w, err, http.StatusInternalServerError)
		return
	}

	response := struct {
		OrderID int64 `json:"order_id"`
	}{
		OrderID: int64(orderID),
	}

	w.Header().Add("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
	w.WriteHeader(http.StatusOK)
}
