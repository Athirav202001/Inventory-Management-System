package main

import (
	"errors"
	"net/http"
	"server/database"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
)

// CurrentUser retrieves the UserID from the Gin context, which is set by the AuthMiddleware.
func CurrentUser(c *gin.Context) (uuid.UUID, error) {
	userID, exists := c.Get("userID")
	if !exists {
		return uuid.Nil, errors.New("user ID not found in context")
	}
	return userID.(uuid.UUID), nil
}

func createProductHandler(c *gin.Context) {
	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := DBConn.Transaction(func(tx *gorm.DB) error {
		userID, err := CurrentUser(c)
		if err != nil {
			return err
		}

		// 1. Create Product
		product := database.Product{
			ID:           uuid.New(),
			ProductCode:  req.ProductCode,
			ProductName:  req.ProductName,
			ProductImage: req.ProductImage,
			HSNCode:      req.HSNCode,
			Active:       true,
			CreatedUser:  userID,
		}
		if err := tx.Create(&product).Error; err != nil {
			return err
		}

		variantOptionsMap := make(map[string]map[string]uuid.UUID)

		// 2. Create Variants and their Options
		for _, vReq := range req.Variants {
			variant := database.Variant{
				ID:        uuid.New(),
				ProductID: product.ID,
				Name:      vReq.Name,
			}
			if err := tx.Create(&variant).Error; err != nil {
				return err
			}

			variantOptionsMap[variant.Name] = make(map[string]uuid.UUID)

			for _, oReq := range vReq.Options {
				option := database.VariantOption{
					ID:        uuid.New(),
					VariantID: variant.ID,
					Value:     oReq,
				}
				if err := tx.Create(&option).Error; err != nil {
					return err
				}
				variantOptionsMap[variant.Name][option.Value] = option.ID
			}
		}

		// 3. Create Sub-Variants
		for _, svReq := range req.SubVariants {
			var optionIDs []string
			for variantName, optionValue := range svReq.Options {
				if options, ok := variantOptionsMap[variantName]; ok {
					if optionID, ok := options[optionValue]; ok {
						optionIDs = append(optionIDs, optionID.String())
					}
				}
			}

			subVariant := database.SubVariant{
				ID:        uuid.New(),
				ProductID: product.ID,
				OptionIDs: optionIDs,
				SKU:       svReq.SKU,
				Stock:     svReq.Stock,
			}
			if err := tx.Create(&subVariant).Error; err != nil {
				return err
			}
		}

		// 4. Calculate and update TotalStock on the product
		var totalStock decimal.Decimal
		for _, svReq := range req.SubVariants {
			totalStock = totalStock.Add(svReq.Stock)
		}
		if err := tx.Model(&product).Update("total_stock", totalStock).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create product: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Product created successfully"})
}

func listProductsHandler(c *gin.Context) {

	_, err := CurrentUser(c)
	if err != nil {
		return
	}
	//Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize

	//Fetch Data
	var products []database.Product
	var total int64

	// Get total count
	if err := DBConn.Model(&database.Product{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count products"})
		return
	}

	// Get paginated products
	if err := DBConn.Order("created_date desc").Limit(pageSize).Offset(offset).Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve products"})
		return
	}

	productIDs := make([]uuid.UUID, len(products))
	for i, p := range products {
		productIDs[i] = p.ID
	}

	var variants []database.Variant
	DBConn.Where("product_id IN ?", productIDs).Find(&variants)

	variantIDs := make([]uuid.UUID, len(variants))
	for i, v := range variants {
		variantIDs[i] = v.ID
	}

	var variantOptions []database.VariantOption
	DBConn.Where("variant_id IN ?", variantIDs).Find(&variantOptions)

	var subVariants []database.SubVariant
	DBConn.Where("product_id IN ?", productIDs).Find(&subVariants)

	variantsByProduct := make(map[uuid.UUID][]VariantResponse)
	subVariantsByProduct := make(map[uuid.UUID][]SubVariantResponse)
	optionsByVariant := make(map[uuid.UUID][]string)
	optionIDToValueMap := make(map[string]string)
	variantIDToNameMap := make(map[uuid.UUID]string)

	for _, v := range variants {
		variantIDToNameMap[v.ID] = v.Name
	}

	for _, opt := range variantOptions {
		optionsByVariant[opt.VariantID] = append(optionsByVariant[opt.VariantID], opt.Value)
		optionIDToValueMap[opt.ID.String()] = opt.Value
	}

	for _, v := range variants {
		variantsByProduct[v.ProductID] = append(variantsByProduct[v.ProductID], VariantResponse{
			ID:      v.ID,
			Name:    v.Name,
			Options: optionsByVariant[v.ID],
		})
	}

	for _, sv := range subVariants {
		svOptions := make(map[string]string)
		for _, optID := range sv.OptionIDs {
			if optValue, ok := optionIDToValueMap[optID]; ok {
				for _, v := range variants {
					for _, o := range optionsByVariant[v.ID] {
						if o == optValue {
							svOptions[v.Name] = optValue
							break
						}
					}
				}
			}
		}

		subVariantsByProduct[sv.ProductID] = append(subVariantsByProduct[sv.ProductID], SubVariantResponse{
			ID:      sv.ID,
			SKU:     sv.SKU,
			Stock:   sv.Stock,
			Options: svOptions,
		})
	}

	responseProducts := make([]ProductResponse, len(products))
	for i, p := range products {
		responseProducts[i] = ProductResponse{
			ID:           p.ID,
			ProductCode:  p.ProductCode,
			ProductName:  p.ProductName,
			ProductImage: p.ProductImage,
			HSNCode:      p.HSNCode,
			TotalStock:   p.TotalStock,
			Variants:     variantsByProduct[p.ID],
			SubVariants:  subVariantsByProduct[p.ID],
		}
	}

	c.JSON(http.StatusOK, PaginatedProductsResponse{
		Products: responseProducts,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	})
}

func addStockHandler(c *gin.Context) {
	_, err := CurrentUser(c)
	if err != nil {
		return
	}
	var req StockTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Quantity.LessThanOrEqual(decimal.Zero) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Quantity must be positive"})
		return
	}

	err = DBConn.Transaction(func(tx *gorm.DB) error {
		// 1. Find the sub-variant
		var subVariant database.SubVariant
		if err := tx.Where("id = ?", req.SubVariantID).First(&subVariant).Error; err != nil {
			return gorm.ErrRecordNotFound
		}

		// 2. Create a stock-in transaction record
		stockTx := database.StockTransaction{
			ID:              uuid.New(),
			ProductID:       subVariant.ProductID,
			SubVariantID:    subVariant.ID,
			Quantity:        req.Quantity,
			TransactionType: "IN",
			TransactionDate: time.Now().UTC(),
		}
		if err := tx.Create(&stockTx).Error; err != nil {
			return err
		}

		// 3.update the stock for sub-variant and product
		if err := tx.Model(&database.SubVariant{}).Where("id = ?", req.SubVariantID).Update("stock", gorm.Expr("stock + ?", req.Quantity)).Error; err != nil {
			return err
		}
		if err := tx.Model(&database.Product{}).Where("id = ?", subVariant.ProductID).Update("total_stock", gorm.Expr("total_stock + ?", req.Quantity)).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Sub-variant not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add stock: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Stock added successfully"})
}

func removeStockHandler(c *gin.Context) {
	_, err := CurrentUser(c)
	if err != nil {
		return
	}
	var req StockTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Quantity.LessThanOrEqual(decimal.Zero) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Quantity must be positive"})
		return
	}

	err = DBConn.Transaction(func(tx *gorm.DB) error {
		var subVariant database.SubVariant
		if err := tx.Set("gorm:query_option", "FOR UPDATE").Where("id = ?", req.SubVariantID).First(&subVariant).Error; err != nil {
			return gorm.ErrRecordNotFound
		}

		if subVariant.Stock.LessThan(req.Quantity) {
			return ErrInsufficientStock
		}

		stockTx := database.StockTransaction{
			ID:              uuid.New(),
			ProductID:       subVariant.ProductID,
			SubVariantID:    subVariant.ID,
			Quantity:        req.Quantity,
			TransactionType: "OUT",
			TransactionDate: time.Now().UTC(),
		}
		if err := tx.Create(&stockTx).Error; err != nil {
			return err
		}
		if err := tx.Model(&database.SubVariant{}).Where("id = ?", req.SubVariantID).Update("stock", gorm.Expr("stock - ?", req.Quantity)).Error; err != nil {
			return err
		}
		if err := tx.Model(&database.Product{}).Where("id = ?", subVariant.ProductID).Update("total_stock", gorm.Expr("total_stock - ?", req.Quantity)).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Sub-variant not found"})
			return
		}
		if err == ErrInsufficientStock {
			c.JSON(http.StatusConflict, gin.H{"error": "Insufficient stock"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove stock: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Stock removed successfully"})
}

func stockReportHandler(c *gin.Context) {
	_, err := CurrentUser(c)
	if err != nil {
		return
	}
	// 1. Parse and validate date range from query parameters
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	if startDateStr == "" || endDateStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start_date and end_date are required"})
		return
	}

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid start_date format. Use YYYY-MM-DD."})
		return
	}
	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid end_date format. Use YYYY-MM-DD."})
		return
	}
	endDate = endDate.Add(24*time.Hour - 1*time.Second)

	type AggregationResult struct {
		SubVariantID uuid.UUID
		StockIn      decimal.Decimal
		StockOut     decimal.Decimal
	}
	var aggResults []AggregationResult

	err = DBConn.Model(&database.StockTransaction{}).
		Select("sub_variant_id, "+
			"SUM(CASE WHEN transaction_type = 'IN' THEN quantity ELSE 0 END) as stock_in, "+
			"SUM(CASE WHEN transaction_type = 'OUT' THEN quantity ELSE 0 END) as stock_out").
		Where("transaction_date BETWEEN ? AND ?", startDate, endDate).
		Group("sub_variant_id").
		Find(&aggResults).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to aggregate stock data: " + err.Error()})
		return
	}

	if len(aggResults) == 0 {
		c.JSON(http.StatusOK, StockReportResponse{
			ReportItems:    []StockReportItem{},
			StartDate:      startDateStr,
			EndDate:        endDateStr,
			TotalStockIn:   decimal.Zero,
			TotalStockOut:  decimal.Zero,
			TotalNetChange: decimal.Zero,
		})
		return
	}

	subVariantIDs := make([]uuid.UUID, len(aggResults))
	for i, r := range aggResults {
		subVariantIDs[i] = r.SubVariantID
	}

	var subVariants []database.SubVariant
	DBConn.Where("id IN ?", subVariantIDs).Find(&subVariants)

	productIDs := make([]uuid.UUID, len(subVariants))
	subVariantMap := make(map[uuid.UUID]database.SubVariant)
	for i, sv := range subVariants {
		productIDs[i] = sv.ProductID
		subVariantMap[sv.ID] = sv
	}

	var products []database.Product
	DBConn.Where("id IN ?", productIDs).Find(&products)
	productMap := make(map[uuid.UUID]database.Product)
	for _, p := range products {
		productMap[p.ID] = p
	}

	var allVariants []database.Variant
	DBConn.Where("product_id IN ?", productIDs).Find(&allVariants)
	var allOptions []database.VariantOption
	DBConn.Where("variant_id IN (SELECT id FROM variants WHERE product_id IN ?)", productIDs).Find(&allOptions)

	optionIDToValueMap := make(map[string]string)
	optionIDToVariantNameMap := make(map[string]string)
	variantIDToNameMap := make(map[uuid.UUID]string)
	for _, v := range allVariants {
		variantIDToNameMap[v.ID] = v.Name
	}
	for _, opt := range allOptions {
		optionIDToValueMap[opt.ID.String()] = opt.Value
		optionIDToVariantNameMap[opt.ID.String()] = variantIDToNameMap[opt.VariantID]
	}

	reportItems := make([]StockReportItem, 0, len(aggResults))
	var totalStockIn, totalStockOut decimal.Decimal

	for _, r := range aggResults {
		sv := subVariantMap[r.SubVariantID]
		p := productMap[sv.ProductID]
		netChange := r.StockIn.Sub(r.StockOut)

		options := make(map[string]string)
		for _, optID := range sv.OptionIDs {
			options[optionIDToVariantNameMap[optID]] = optionIDToValueMap[optID]
		}

		reportItems = append(reportItems, StockReportItem{
			ProductID:         p.ID,
			ProductName:       p.ProductName,
			SubVariantID:      sv.ID,
			SubVariantSKU:     sv.SKU,
			SubVariantOptions: options,
			StockIn:           r.StockIn,
			StockOut:          r.StockOut,
			NetChange:         netChange,
		})
		totalStockIn = totalStockIn.Add(r.StockIn)
		totalStockOut = totalStockOut.Add(r.StockOut)
	}

	c.JSON(http.StatusOK, StockReportResponse{
		ReportItems:    reportItems,
		StartDate:      startDateStr,
		EndDate:        endDateStr,
		TotalStockIn:   totalStockIn,
		TotalStockOut:  totalStockOut,
		TotalNetChange: totalStockIn.Sub(totalStockOut),
	})
}
