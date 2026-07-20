package routes

import (
	"ecommerce-backend-go/internal/controllers"
	"ecommerce-backend-go/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Global Middleware
	r.Use(middleware.ErrorHandler())
	// You might want to add CORS middleware here if needed

	// Swagger setup
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Controllers
	userController := controllers.NewUserController()
	productController := controllers.NewProductController()
	receiptController := controllers.NewReceiptController()

	api := r.Group("/api")
	{
		// Users routes
		users := api.Group("/users")
		{
			users.POST("/register", userController.Register)
			users.POST("/login", userController.Login)

			// Protected user routes
			usersProtected := users.Group("/")
			usersProtected.Use(middleware.AuthMiddleware())
			{
				usersProtected.GET("/:id", userController.GetUser)
				usersProtected.PUT("/:id", userController.UpdateUser)
				usersProtected.DELETE("/:id", userController.DeleteUser)
			}
		}

		// Products routes
		products := api.Group("/products")
		{
			// Public routes
			products.GET("", productController.GetAllProducts)
			products.GET("/:id", productController.GetProduct)

			// Protected product routes (admin only ideally, but we use generic auth for now)
			productsProtected := products.Group("/")
			productsProtected.Use(middleware.AuthMiddleware())
			{
				productsProtected.POST("", productController.CreateProduct)
				productsProtected.PUT("/:id", productController.UpdateProduct)
				productsProtected.DELETE("/:id", productController.DeleteProduct)
			}
		}

		// Receipts routes
		receipts := api.Group("/receipts")
		receipts.Use(middleware.AuthMiddleware()) // All receipt operations should be authenticated
		{
			receipts.POST("", receiptController.CreateReceipt)
			receipts.GET("", receiptController.GetAllReceipts)
			receipts.GET("/:id", receiptController.GetReceipt)
			receipts.GET("/user/:userId", receiptController.GetUserReceipts)
			receipts.DELETE("/:id", receiptController.DeleteReceipt)
		}
	}

	return r
}
