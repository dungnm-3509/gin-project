package main

import (
	"log"
	"net/http"
	"os"

	"github.com/chavis/sun-prj2-gin/internal/controllers"
	"github.com/chavis/sun-prj2-gin/internal/middlewares"
	"github.com/chavis/sun-prj2-gin/internal/models"
	"github.com/chavis/sun-prj2-gin/internal/repositories"
	"github.com/chavis/sun-prj2-gin/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/chavis/sun-prj2-gin/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title RealWorld API
// @version 1.0
// @description This is a RealWorld API server built with Gin and GORM.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @description Type "Token " followed by a space and then your JWT token.

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	models.InitDB()

	userRepo := repositories.NewUserRepository(models.DB)
	userService := services.NewUserService(userRepo)
	userCtrl := controllers.NewUserController(userService)
	profileService := services.NewProfileService(userRepo)
	profileCtrl := controllers.NewProfileController(profileService)
	articleRepo := repositories.NewArticleRepository(models.DB)
	articleService := services.NewArticleService(articleRepo, userRepo)
	articleCtrl := controllers.NewArticleController(articleService)
	commentRepo := repositories.NewCommentRepository(models.DB)
	commentService := services.NewCommentService(commentRepo, articleRepo, userRepo)
	commentCtrl := controllers.NewCommentController(commentService)

	r := gin.Default()

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api")
	{
		// User routes
		api.POST("/users", userCtrl.Register)
		api.POST("/users/login", userCtrl.Login)
		api.GET("/user", middlewares.AuthMiddleware(), userCtrl.GetCurrentUser)
		api.PUT("/user", middlewares.AuthMiddleware(), userCtrl.UpdateUser)

		// Profile routes
		api.GET("/profiles/:username", middlewares.AuthOptionalMiddleware(), profileCtrl.GetProfile)
		api.POST("/profiles/:username/follow", middlewares.AuthMiddleware(), profileCtrl.Follow)
		api.DELETE("/profiles/:username/follow", middlewares.AuthMiddleware(), profileCtrl.Unfollow)

		// Article routes
		api.GET("/articles", middlewares.AuthOptionalMiddleware(), articleCtrl.List)
		api.GET("/articles/feed", middlewares.AuthMiddleware(), articleCtrl.Feed)
		api.GET("/articles/:slug", middlewares.AuthOptionalMiddleware(), articleCtrl.Get)
		api.POST("/articles", middlewares.AuthMiddleware(), articleCtrl.Create)
		api.PUT("/articles/:slug", middlewares.AuthMiddleware(), articleCtrl.Update)
		api.DELETE("/articles/:slug", middlewares.AuthMiddleware(), articleCtrl.Delete)
		api.POST("/articles/:slug/favorite", middlewares.AuthMiddleware(), articleCtrl.Favorite)
		api.DELETE("/articles/:slug/favorite", middlewares.AuthMiddleware(), articleCtrl.Unfavorite)

		// Comment routes
		api.POST("/articles/:slug/comments", middlewares.AuthMiddleware(), commentCtrl.Create)
		api.GET("/articles/:slug/comments", middlewares.AuthOptionalMiddleware(), commentCtrl.List)
		api.DELETE("/articles/:slug/comments/:id", middlewares.AuthMiddleware(), commentCtrl.Delete)

		// Tag routes
		api.GET("/tags", articleCtrl.GetTags)

		api.GET("/ping", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "pong",
			})
		})
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
