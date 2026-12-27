package main

import (
	"log"

	"github.com/gin-gonic/gin"
)

func listBooks(c *gin.Context) {
	c.JSON(200, []string{"Солярис", "Дюна"})

}

func main() {
	r := gin.Default()
	r.GET("/books", listBooks)
	r.SetTrustedProxies(nil)
	log.Fatal(r.Run("127.0.0.1:8080"))
}

type BookInput struct {
	Title  string `json:"title" binding:"required"`
	Author string `json:"author" binding:"required"`
	Copies *int   `json:"copies" binding:"required,gte=0"`
}

// Указатель *int позволяет принять ноль и заметить отсутствие copies. Правило gte=0 исключает отрицательные числа.
// Для строк из пробелов добавьте проверку strings.TrimSpace
