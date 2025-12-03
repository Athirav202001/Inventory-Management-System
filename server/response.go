package main

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type SubVariantResponse struct {
	ID      uuid.UUID         `json:"id"`
	SKU     string            `json:"sku"`
	Stock   decimal.Decimal   `json:"stock"`
	Options map[string]string `json:"options"`
}

type VariantResponse struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Options []string  `json:"options"`
}

type ProductResponse struct {
	ID           uuid.UUID            `json:"id"`
	ProductCode  string               `json:"product_code"`
	ProductName  string               `json:"product_name"`
	ProductImage string               `json:"product_image"`
	HSNCode      string               `json:"hsn_code"`
	TotalStock   decimal.Decimal      `json:"total_stock"`
	Variants     []VariantResponse    `json:"variants"`
	SubVariants  []SubVariantResponse `json:"sub_variants"`
}

type PaginatedProductsResponse struct {
	Products []ProductResponse `json:"products"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}

type StockReportItem struct {
	ProductID         uuid.UUID         `json:"product_id"`
	ProductName       string            `json:"product_name"`
	SubVariantID      uuid.UUID         `json:"sub_variant_id"`
	SubVariantSKU     string            `json:"sub_variant_sku"`
	SubVariantOptions map[string]string `json:"sub_variant_options"`
	StockIn           decimal.Decimal   `json:"stock_in"`
	StockOut          decimal.Decimal   `json:"stock_out"`
	NetChange         decimal.Decimal   `json:"net_change"`
}

type StockReportResponse struct {
	ReportItems    []StockReportItem `json:"report_items"`
	StartDate      string            `json:"start_date"`
	EndDate        string            `json:"end_date"`
	TotalStockIn   decimal.Decimal   `json:"total_stock_in"`
	TotalStockOut  decimal.Decimal   `json:"total_stock_out"`
	TotalNetChange decimal.Decimal   `json:"total_net_change"`
}
