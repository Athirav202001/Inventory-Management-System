package main

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CreateProductRequest struct {
	ProductCode  string                    `json:"product_code" binding:"required"`
	ProductName  string                    `json:"product_name" binding:"required"`
	ProductImage string                    `json:"product_image"`
	HSNCode      string                    `json:"hsn_code"`
	Variants     []VariantRequest          `json:"variants"`
	SubVariants  []SubVariantCreateRequest `json:"sub_variants"`
}

type VariantRequest struct {
	Name    string   `json:"name" binding:"required"`
	Options []string `json:"options" binding:"required"`
}

type SubVariantCreateRequest struct {
	Options map[string]string `json:"options" binding:"required"`
	SKU     string            `json:"sku" binding:"required"`
	Stock   decimal.Decimal   `json:"stock"`
}

type StockTransactionRequest struct {
	SubVariantID uuid.UUID       `json:"sub_variant_id" binding:"required"`
	Quantity     decimal.Decimal `json:"quantity" binding:"required"`
}
