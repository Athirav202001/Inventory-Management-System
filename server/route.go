package main

import (
	auth "server/server/Auth"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup) {
	authHandler := &auth.AuthHandler{DB: DBConn}
	api.POST("/register", authHandler.Register)
	api.POST("/login", authHandler.Login)

	protected := api.Group("/", auth.AuthMiddleware())
	{
		// product routes
		protected.POST("/products", createProductHandler)
		protected.GET("/products", listProductsHandler)
		// stock transactions
		protected.POST("/stock/add", addStockHandler)
		protected.POST("/stock/remove", removeStockHandler)
		// stock report
		protected.GET("/stock/report", stockReportHandler)
	}
}
