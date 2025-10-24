package main

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

func MulForm() {
	router := gin.Default()

	router.POST("/form_post", func(c *gin.Context) {
	    msg := c.PostForm("message")
	    nick := c.DefaultPostForm("nick", "anonymous")

	    c.JSON(http.StatusOK, gin.H{
	        "status" : "posted",
	        "message": msg,
	        "nick"   : nick,
	    })
	})

	router.Run(":8080") // listen and serve on 0.0.0.0:8080
}