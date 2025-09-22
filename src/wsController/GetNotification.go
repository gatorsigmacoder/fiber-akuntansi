package wscontroller

import (
	"log"

	"github.com/gatorsigmacoder/fiber-akuntansi/src/websocketRegistry"
	"github.com/gofiber/contrib/websocket"
)

func GetNotification(c *websocket.Conn) {
	defer c.Close()
	userID := c.Params("userID")
	websocketRegistry.Registry.Register(userID, c)
	defer websocketRegistry.Registry.Unregister(userID, c)

	for {
		mt, msg, err := c.ReadMessage()
		if err != nil {
			log.Println("read error:", err)
			break
		}
		log.Printf("recv from %s: %s", userID, msg)

		err = c.WriteMessage(mt, msg)
		if err != nil {
			log.Println("write error:", err)
			break
		}
	}

	//data notification harus berbentuk json agar bisa diterima FE dengan format data, message dan type
}
