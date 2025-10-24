package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func LogColor() {
	// gin.DisableConsoleColor() // 禁用控制台颜色
	// router := gin.Default()

	// router.GET("/ping", func(c *gin.Context) {
	//     c.String(http.StatusOK, "pong")
	// })
	// router.Run(":8080")
	

	//Always colorize logs:
	gin.ForceConsoleColor()
	router := gin.Default()

	router.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})
	router.Run(":8080")
}