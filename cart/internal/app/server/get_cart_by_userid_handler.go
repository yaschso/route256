package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	"sort"
	"strconv"
)

type CartItemResponse struct {
	Sku   uint64 `json:"sku"`
	Name  string `json:"name"`
	Count uint32 `json:"count"`
	Price uint32 `json:"price"`
}
type GetCartByUserIDResponse struct {
	Items      []CartItemResponse `json:"items"`
	TotalPrice uint32             `json:"total_price"`
}

func (s *Server) GetCartByUserIDHandler(w http.ResponseWriter, r *http.Request) {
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
	if s.cartService == nil {
		MakeErrorResponse(w, errors.New("cart service is not initialized"), http.StatusNotFound)
		return
	}
	cart, err := s.cartService.GetCart(r.Context(), model.UserID(userid))
	if errors.Is(err, model.ErrCartNotFound) {
		MakeErrorResponse(w, err, http.StatusNotFound)
	}
	if err != nil {
		MakeErrorResponse(w, err, http.StatusInternalServerError)
		return
	}

	if cart == nil {
		MakeErrorResponse(w, errors.New("cart not found"), http.StatusNotFound)
		return
	}

	items := cart.Items
	if len(items) == 0 {
		MakeErrorResponse(w, errors.New("empty cart"), http.StatusNotFound)
		return
	}

	response := &GetCartByUserIDResponse{Items: make([]CartItemResponse, 0, len(cart.Items))}
	for _, item := range cart.Items {
		response.Items = append(response.Items, CartItemResponse{
			Sku:   uint64(item.Sku),
			Name:  item.Name,
			Count: item.Count,
			Price: item.Price,
		})
		response.TotalPrice += item.Price * item.Count
	}

	sort.Slice(response.Items, func(i, j int) bool {
		return response.Items[i].Sku < response.Items[j].Sku
	})

	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		MakeErrorResponse(w, err, http.StatusInternalServerError)

		return
	}
}
