package model

import "errors"

var ErrReviewsNotFound = errors.New("reviews by sku not found")
var ErrProductNotFound = errors.New("product not found")
var ErrCartNotFound = errors.New("cart not found")
