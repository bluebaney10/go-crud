package main

import (
	"github.com/bluebaney10/go-crud/controllers"
	"github.com/bluebaney10/go-crud/initializers"
	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnv()
  initializers.ConnectToDb()
}

func main() {
	router := gin.Default()
  router.POST("/posts", controllers.PostCreate)
  router.GET("/posts", controllers.PostAll)
  router.GET("/posts/:id", controllers.PostById)
  router.PUT("/posts/:id", controllers.PostUpdate)
  router.DELETE("/posts/:id", controllers.PostDelete)
  router.Run()
}