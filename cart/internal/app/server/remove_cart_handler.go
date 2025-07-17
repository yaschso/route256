package server

import (
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	"strconv"
)

func (s *Server) RemoveCartHandler(w http.ResponseWriter, r *http.Request) {

	userIDRaw := r.PathValue("user_id")
	userid, err := strconv.ParseUint(userIDRaw, 10, 64)
	if err != nil {
		MakeResponse(w, err, http.StatusBadRequest)
		return
	}

	if userid <= 0 {
		MakeResponse(w, errors.New("wrong userid"), http.StatusBadRequest)

		return
	}

	err = s.cartService.RemoveCart(r.Context(), model.UserID(userid))
	if err != nil {
		MakeResponse(w, err, http.StatusInternalServerError)
		return
	}

	MakeResponse(w, nil, http.StatusOK)
}
