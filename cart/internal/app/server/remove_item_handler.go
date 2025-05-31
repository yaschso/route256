package server

import (
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	"strconv"
)

func (s *Server) RemoveItemHandler(w http.ResponseWriter, r *http.Request) {

	userIDRaw := r.PathValue("user_id")
	userid, err := strconv.ParseUint(userIDRaw, 10, 64)
	if err != nil {
		MakeErrorResponse(w, err, http.StatusBadRequest)
		return
	}

	skuRaw := r.PathValue("sku_id")
	sku, err := strconv.ParseUint(skuRaw, 10, 64)
	if err != nil {
		MakeErrorResponse(w, err, http.StatusBadRequest)
		return
	}
	if sku <= 0 || userid <= 0 {
		MakeErrorResponse(w, errors.New("wrong sku or userid"), http.StatusBadRequest)

		return
	}

	err = s.cartService.RemoveItem(r.Context(), model.UserID(userid), model.Sku(sku))
	if err != nil {
		MakeErrorResponse(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}
