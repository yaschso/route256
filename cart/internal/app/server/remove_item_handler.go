package server

import (
	"errors"
	"net/http"
	"route256/cart/internal/domain/model"
	"route256/cart/pkg/logger"
	"strconv"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

func (s *Server) RemoveItemHandler(w http.ResponseWriter, r *http.Request) {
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

	userid, err := strconv.ParseUint(userIDRaw, 10, 64)
	if err != nil {
		MakeResponse(w, err, http.StatusBadRequest)
		return
	}

	sku, err := strconv.ParseUint(skuRaw, 10, 64)
	if err != nil {
		MakeResponse(w, err, http.StatusBadRequest)
		return
	}
	if sku <= 0 || userid <= 0 {
		MakeResponse(w, errors.New("wrong sku or userid"), http.StatusBadRequest)
		return
	}

	err = s.cartService.RemoveItem(ctx, model.UserID(userid), model.Sku(sku))
	if err != nil {
		MakeResponse(w, err, http.StatusInternalServerError)
		return
	}

	MakeResponse(w, nil, http.StatusNoContent)
}
