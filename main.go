package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/iamrajatsharma/user-crud-app/config"
	"github.com/iamrajatsharma/user-crud-app/database"
	handler "github.com/iamrajatsharma/user-crud-app/handlers"
	"github.com/iamrajatsharma/user-crud-app/repositories"
	"github.com/iamrajatsharma/user-crud-app/routes"
	"github.com/iamrajatsharma/user-crud-app/services"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {

	// load config
	cfg, err := config.LoadConfig()

	if err != nil {
		return err
	}

	// connect database
	db, err := database.ConnectDatabase(cfg.DatabaseUrl)
	if err != nil {
		return err
	}

	defer db.Close()

	// initialize gin router
	router := gin.Default()
	gin.SetMode(gin.DebugMode)

	router.GET("/", func(ctx *gin.Context) {
		ctx.Redirect(http.StatusMovedPermanently, "/health")
	})

	start := time.Now()
	router.GET("/health", func(ctx *gin.Context) {
		end := fmt.Sprintf("Server is running from %.2f minutes", time.Since(start).Minutes())
		ctx.JSON(http.StatusOK, gin.H{
			"message": "Server is up & running from ",
			"upTime":  end,
		})
	})

	// repository
	userRepo := repositories.NewUserRepository(db)

	// service
	userService := services.NewUserService(userRepo)

	//handler
	userHandler := handler.NewUserHandler(userService)

	// routes
	routes.UserRoutes(router, userHandler)

	if err := router.Run(":" + cfg.AppPort); err != nil {
		return err
	}
	return nil

}
