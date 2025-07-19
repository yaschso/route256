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

func (s *Server) RemoveCartHandler(w http.ResponseWriter, r *http.Request) {
	handlerLogger := logger.FromRequest(r, s.logger)
	ctx := logger.ToContext(r.Context(), handlerLogger)

	ctx, span := otel.Tracer("cart-service").Start(ctx, "RemoveCartHandler")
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

	err = s.cartService.RemoveCart(ctx, model.UserID(userid))
	if err != nil {
		MakeResponse(w, err, http.StatusInternalServerError)
		return
	}

	MakeResponse(w, nil, http.StatusNoContent)
}
