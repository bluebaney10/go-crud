package main

import (
	"github.com/bluebaney10/go-crud/initializers"
	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnv()
  initializers.ConnectToDb()
}

func main() {
	router := gin.Default()
    router.GET("/ping", func(c *gin.Context) {
    c.JSON(200, gin.H{
      "message": "pong",
    })
  })
  router.Run()
}