package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 通常情况下，JSON会将特殊的HTML字符替换为它们的unicode实体表示
// 例如 < 会被替换为 \u003c。如果你希望直接编码这些字符而不进行转义，可以使用 PureJSON 方法。
func PureJSON() {
	r := gin.Default()

	// Serves unicode entities
	r.GET("/json", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"html": "<b>Hello, world!</b>",
		})
	})

	// Serves literal characters
	r.GET("/purejson", func(c *gin.Context) {
		c.PureJSON(http.StatusOK, gin.H{
			"html": "<b>Hello, world!</b>",
		})
	})

	// listen and serve on 0.0.0.0:8080
	r.Run(":8080")
}