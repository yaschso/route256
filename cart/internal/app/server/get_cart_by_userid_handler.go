package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	"route256/cart/pkg/logger"
	"sort"
	"strconv"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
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
	handlerLogger := logger.FromRequest(r, s.logger)
	ctx := logger.ToContext(r.Context(), handlerLogger)

	ctx, span := otel.Tracer("cart-service").Start(ctx, "GetCartByUserIDHandler")
	defer span.End()

	userIDRaw := r.PathValue("user_id")
	span.SetAttributes(
		attribute.String("user_id", userIDRaw),
	)

	userid, err := strconv.ParseUint(userIDRaw, 10, 64)
	if err != nil {
		MakeResponse(w, err, http.StatusBadRequest)
		return
	}

	if userid <= 0 {
		MakeResponse(w, errors.New("wrong userid"), http.StatusBadRequest)
		return
	}
	if s.cartService == nil {
		MakeResponse(w, errors.New("cart service is not initialized"), http.StatusNotFound)
		return
	}
	cart, err := s.cartService.GetCart(ctx, model.UserID(userid))
	if errors.Is(err, model.ErrCartNotFound) {
		MakeResponse(w, err, http.StatusNotFound)
		return
	}
	if err != nil {
		MakeResponse(w, err, http.StatusInternalServerError)
		return
	}

	if cart == nil {
		MakeResponse(w, errors.New("cart not found"), http.StatusNotFound)
		return
	}

	items := cart.Items
	if len(items) == 0 {
		MakeResponse(w, errors.New("empty cart"), http.StatusNotFound)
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

	MakeResponse(w, nil, http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		MakeResponse(w, err, http.StatusInternalServerError)
		return
	}
}
