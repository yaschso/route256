package model

type SKU int64
type StockItem struct {
	SKU        SKU    `json:"sku"`
	TotalCount uint32 `json:"total_count"`
	Reserved   uint32 `json:"reserved"`
}
