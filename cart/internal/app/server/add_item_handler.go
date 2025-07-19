package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	"route256/cart/pkg/logger"
	"strconv"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type AddItemRequest struct {
	Count uint32 `json:"count"`
}

func (s *Server) AddItemHandler(w http.ResponseWriter, r *http.Request) {

	handlerLogger := logger.FromRequest(r, s.logger)
	ctx := logger.ToContext(r.Context(), handlerLogger)
	ctx, span := otel.Tracer("cart-service").Start(ctx, "AddItemHandler")
	defer span.End()

	userIDRaw := r.PathValue("user_id")
	skuRaw := r.PathValue("sku_id")
	span.SetAttributes(
		attribute.String("user_id", userIDRaw),
		attribute.String("sku", skuRaw),
	)

	var request AddItemRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		logger.LogWithLevel(ctx, "error", "failed to decode request", "error", err)
		MakeResponse(w, err, http.StatusBadRequest)
		return
	}

	userid, err := strconv.ParseUint(userIDRaw, 10, 64)
	if err != nil {
		logger.LogWithLevel(ctx, "error", "bad user_id", "error", err)
		MakeResponse(w, err, http.StatusBadRequest)
		return
	}

	sku, err := strconv.ParseUint(skuRaw, 10, 64)
	if err != nil {
		logger.LogWithLevel(ctx, "error", "bad sku_id", "error", err)
		MakeResponse(w, err, http.StatusBadRequest)
		return
	}
	if request.Count <= 0 || sku <= 0 || userid <= 0 {
		logger.LogWithLevel(ctx, "error", "wrong sku or userid or count", "error", err)
		MakeResponse(w, errors.New("wrong sku or userid or count"), http.StatusBadRequest)

		return
	}

	err = s.cartService.AddItem(ctx, model.UserID(userid), model.CartItem{
		Sku:   model.Sku(sku),
		Count: request.Count,
	})
	if err != nil {
		if errors.Is(err, model.ErrProductNotFound) {
			logger.LogWithLevel(ctx, "error", "product not found", "sku", sku)
			MakeResponse(w, err, http.StatusPreconditionFailed)
			return
		}
		logger.LogWithLevel(ctx, "error", "failed to add item to cart", "error", err)
		MakeResponse(w, err, http.StatusInternalServerError)
		return
	}
	logger.LogWithLevel(ctx, "info", "item added to cart", "sku", sku, "user", userid, "count", request.Count)

	MakeResponse(w, nil, http.StatusOK)
}
