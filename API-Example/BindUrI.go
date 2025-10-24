package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
	
)

type Person3 struct {
	ID string `uri:"id" binding:"required,uuid"`
	Name string `uri:"name" binding:"required"`
}

func BindUrl() {
	router := gin.Default()
	router.GET("/:name/:id", func(c *gin.Context) {
		var person Person3
		if err := c.ShouldBindUri(&person); err != nil { 
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}
		c.JSON(http.StatusOK, gin.H{"name": person.Name, "uuid": person.ID})
	})
	router.Run(":8080")
}