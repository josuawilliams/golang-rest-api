package main

import (
	"golang-rest-api/internal/delivery/http/handler"
	"golang-rest-api/internal/infrastructure/pgsql"
	"golang-rest-api/internal/usecase"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("error loading .env file")
	}
	log.Println("environment variables loaded successfully")

	pgdb , err := pgsql.Init()
	if err != nil {
		log.Println("failed to initialize database")
	}
	if pgdb != nil {
		log.Println("database connection is good")
	}

	r := gin.Default()
	
	r.Use(cors.New(cors.Config{
    AllowOrigins:     []string{"*"},
    AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
    AllowHeaders:     []string{"Content-Type", "Authorization"},
    AllowCredentials: true,
}))

	// Init Auth Usecase
	userRepo := pgsql.NewUserRepository(pgdb)
	authUsecase := usecase.NewAuthUsecase(userRepo, "MY_SECRET_KEY")

	// Init Auth Handler (REGISTER ROUTE MASUK SINI)
	handler.NewAuthHandler(r, authUsecase)

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Hello, World!",
		})
	})
	r.Run()
}
