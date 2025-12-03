package main

import (
	"fmt"
	"net/http"
	"server/database"

	"gorm.io/gorm"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

var DBConn *gorm.DB

func main() {
	fmt.Println("Server is running...")

	db, err := database.ConnectDB()
	if err != nil {
		fmt.Println("DB Connection Failed:", err)
		return
	}

	DBConn = db

	fmt.Println("DB connected & migrated successfully!")

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true, // More permissive for local development
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// Serve static files from the ../client directory.
	// The path "../client" correctly points from d:\Assess\server to d:\Assess\client.
	r.Static("/client", "../client")

	// Serve static files from the ./auth directory (d:\Assess\server\auth).
	// This will make http://localhost:8080/auth/login.html work.
	r.Static("/auth", "./auth")

	// API routes
	api := r.Group("/api")
	RegisterRoutes(api)

	// Redirect the root URL to the login page
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/auth/login.html")
	})

	r.Run(":8080")

}
