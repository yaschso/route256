package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	"strconv"
)

type AddItemRequest struct {
	Count uint32 `json:"count"`
}

func (s *Server) AddItemHandler(w http.ResponseWriter, r *http.Request) {
	var request AddItemRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		MakeErrorResponse(w, err, http.StatusBadRequest)
		return
	}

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
	if request.Count <= 0 || sku <= 0 || userid <= 0 {
		MakeErrorResponse(w, errors.New("wrong sku or userid or count"), http.StatusBadRequest)

		return
	}

	err = s.cartService.AddItem(r.Context(), model.UserID(userid), model.CartItem{
		Sku:   model.Sku(sku),
		Count: request.Count,
	})
	if err != nil {
		if errors.Is(err, model.ErrProductNotFound) {
			MakeErrorResponse(w, err, http.StatusPreconditionFailed)
			return
		}

		MakeErrorResponse(w, err, http.StatusInternalServerError)
		return
	}

	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}
