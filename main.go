package main

import (
	"log"
	"os"
	"time"

	"github.com/gatorsigmacoder/fiber-akuntansi/src/database"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/routes"
	"github.com/gatorsigmacoder/fiber-akuntansi/src/utils"
	wsroutes "github.com/gatorsigmacoder/fiber-akuntansi/src/wsRoutes"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Can't read environment")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = ":3001" // Default port
	}
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins:     "https://finance.sesasi.xyz, http://localhost:4200, http://localhost:4000",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-Requested-With",
		AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS, PATCH",
		AllowCredentials: true,
	}))

	app.Get("/health", func(c *fiber.Ctx) error {
		data := fiber.Map{
			"status":  "UP",
			"version": "1.0.0",
			"uptime":  time.Since(time.Now()).String(),
		}
		return utils.Success(c, fiber.StatusOK, "Ok", data, nil)
	})

	api := app.Group("/api/v1")
	database.DatabaseInit()
	routes.RouteInit(api)
	wsroutes.WsRoutes(app)
	err = app.Listen(port)
	if err != nil {
		log.Fatal("Error on starting app : " + err.Error())
	}
}
