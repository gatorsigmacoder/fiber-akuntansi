package wsroutes

import (
	wscontroller "github.com/gatorsigmacoder/fiber-akuntansi/src/wsController"
	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
)

func WsRoutes(app *fiber.App) {
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			c.Locals("allowed", true)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	app.Get("/ws/get-notif/:userID", websocket.New(wscontroller.GetNotification))
}
