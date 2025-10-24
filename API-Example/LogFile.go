package main

import (
	"io"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func LogFile() {
	gin.DisableConsoleColor()

	// Logging to a file.
	f, _ := os.Create("gin.log")
	gin.DefaultWriter = io.MultiWriter(f)

	router := gin.Default()
	router.GET("/ping",func(c *gin.Context){
		c.String(http.StatusOK, "pong")
	})

	router.Run(":8080")
}