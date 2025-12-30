package main

import (
	"github.com/bluebaney10/go-crud/initializers"
	"github.com/bluebaney10/go-crud/models"
)

func init() {
	initializers.LoadEnv()
	initializers.ConnectToDb()
}

func main() {
  initializers.DB.AutoMigrate(&models.Post{})
}