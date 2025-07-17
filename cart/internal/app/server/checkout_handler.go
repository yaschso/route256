package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	"route256/cart/pkg/logger"
	"strconv"
)

func (s *Server) CheckoutHandler(w http.ResponseWriter, r *http.Request) {

	handlerLogger := logger.FromRequest(r, s.logger)
	ctx := logger.ToContext(r.Context(), handlerLogger)

	userIDRaw := r.PathValue("user_id")
	userid, err := strconv.ParseUint(userIDRaw, 10, 64)
	if err != nil {
		logger.LogWithLevel(ctx, "error", "bad user_id", "error", err)
		MakeResponse(w, err, http.StatusBadRequest)
		return
	}
	if userid <= 0 {
		logger.LogWithLevel(ctx, "error", "wrong userid", "error", err)
		MakeResponse(w, errors.New("wrong userid"), http.StatusBadRequest)
		return
	}

	cart, err := s.cartService.GetCart(r.Context(), model.UserID(userid))

	if err != nil {
		logger.LogWithLevel(ctx, "error", "cart not found", "error", err)
		MakeResponse(w, err, http.StatusNotFound)
		return
	}
	if cart == nil || cart.Items == nil || len(cart.Items) == 0 {
		logger.LogWithLevel(ctx, "error", "empty cart", "error", err)
		MakeResponse(w, err, http.StatusNotFound)
		return
	}

	orderID, err := s.cartService.Checkout(r.Context(), *cart)
	if err != nil {
		logger.LogWithLevel(ctx, "error", "cart checkout error", "error", err)
		MakeResponse(w, err, http.StatusInternalServerError)
		return
	}

	response := struct {
		OrderID int64 `json:"order_id"`
	}{
		OrderID: int64(orderID),
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		logger.LogWithLevel(ctx, "error", "failed to encode response", "error", err)
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
	logger.LogWithLevel(ctx, "info", "cart checkout", "user", userid)

	MakeResponse(w, nil, http.StatusOK)
}
