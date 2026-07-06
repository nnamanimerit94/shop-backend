package routes

import (
	"shopbackend/handlers"
	"shopbackend/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")

	// --- Public routes ---
	api.POST("/signup", handlers.Signup)
	api.POST("/login", handlers.Login)
	api.GET("/products", handlers.ListProducts)
	api.GET("/settings", handlers.GetSettings)

	// --- Buyer routes (any logged-in user) ---
	buyer := api.Group("/")
	buyer.Use(middleware.AuthRequired())
	{
		buyer.POST("/checkout", handlers.Checkout)
		buyer.GET("/my-orders", handlers.MyOrders)
		buyer.GET("/my-credit", handlers.MyCreditSummary)
	}

	// --- Owner-only routes ---
	admin := api.Group("/admin")
	admin.Use(middleware.AuthRequired(), middleware.OwnerOnly())
	{
		admin.POST("/products", handlers.CreateProduct)
		admin.PATCH("/products/:id", handlers.UpdateStock)

		admin.GET("/orders/pending", handlers.PendingOrders)
		admin.POST("/orders/:id/confirm", handlers.ConfirmPayment)
		admin.POST("/orders/:id/reject", handlers.RejectPayment)

		admin.GET("/users", handlers.AllUsers)
		admin.GET("/users/:id", handlers.UserDetail)
		admin.POST("/users/:id/settle-credit", handlers.SettleCredit)

		admin.GET("/ranking/weekly", handlers.WeeklyRanking)
		admin.PATCH("/settings", handlers.UpdateSettings)
	}
}
