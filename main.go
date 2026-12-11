package main


import (
	"log"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// 1. Creamos la instancia de la aplicación Fiber
	app := fiber.New()
    a := 3;
    b := 4;

    ca := a+b;

	// 2. Ruta básica GET "/"
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString(fmt.Sprintf("Hola mundo %d", ca))
	})

	// 3. Ruta con parámetro dinámico y respuesta en JSON
	app.Get("/saludo/:nombre", func(c *fiber.Ctx) error {
		nombre := c.Params("nombre")

		return c.JSON(fiber.Map{
			"mensaje": "Bienvenido a Go",
			"nombre":  nombre,
		})
	})

	// 4. Iniciamos el servidor en el puerto 3000 y capturamos cualquier error
	log.Fatal(app.Listen(":3000"))
}
