package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"captura/internal/handlers"
)



func main() {
	r := gin.Default()
	r.GET("/health", handlers.Health)

	if err := r.Run("localhost:8080"); err != nil {
		log.Fatal(err)
	}
}