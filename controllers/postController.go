package controllers

import (
	"net/http"

	"github.com/bluebaney10/go-crud/initializers"
	"github.com/bluebaney10/go-crud/models"
	"github.com/gin-gonic/gin"
)

func PostCreate(c *gin.Context) {
	//Get data off req body
	var body struct {
		Title   string `json:"title"`
		Body    string `json:"body"`
 	}

	if c.Bind(&body) != nil {
		c.JSON(http.StatusBadRequest,gin.H{
		"error": "Failed to read body",
		})

	    return
	}

	//Create a post
	post := models.Post{Title: body.Title, Body: body.Body}

    result := initializers.DB.Create(&post)

	if result.Error != nil {
		c.JSON(http.StatusBadRequest,gin.H{
		"error": "Failed to create user",
		})
        return
   }

	//Return it
	c.JSON(200, gin.H{
		"post": post,
	})
}

func PostAll(c *gin.Context) {
	//Get the posts
	var posts []models.Post
	initializers.DB.Find(&posts)

	//Respond with them
		c.JSON(200, gin.H{
		"post": posts,
	})
}

func PostById(c *gin.Context) {
	//Get id off url
	id := c.Param("id")

	//Get the posts
	var post models.Post
	initializers.DB.First(&post,id)

	//Respond with them
		c.JSON(200, gin.H{
		"post": post,
	})
}

func PostUpdate(c *gin.Context) {
	//Get id off url
	id := c.Param("id")

	//Get the data off req body
	var body struct {
		Title   string `json:"title"`
		Body    string `json:"body"`
 	}

	if c.Bind(&body) != nil {
		c.JSON(http.StatusBadRequest,gin.H{
		"error": "Failed to read body",
		})

	    return
	}

	//Find the post were updating
	var post models.Post
	result := initializers.DB.First(&post, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Post not found",
		})
		return
	}

	//Update it
	initializers.DB.Model(&post).Updates(models.Post{Title: body.Title, Body: body.Body})

	//Reload to get updated data
	initializers.DB.First(&post, id)

	//Respond with it
	c.JSON(200, gin.H{
		"post": post,
	})
}

func PostDelete(c *gin.Context) {
		//Get id off url
		id := c.Param("id")

		//Delete the post
		initializers.DB.Delete(&models.Post{}, id)

		//Respond with it
		c.Status(200)
}