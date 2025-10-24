package main

import (
	"fmt"
	"net/http"
	"github.com/gin-gonic/gin"
)

func CustomRecovery() {
	r := gin.New()

	r.Use(gin.Logger())

	r.Use(gin.CustomRecovery(func(c *gin.Context, recover any){
		if err, ok := recover.(string); ok {
			c.String(http.StatusInternalServerError, fmt.Sprintf("err : %s", err))
		}
	}))

	r.GET("/panic", func(c *gin.Context) {
		panic("oh no")
	})

	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello, World!")
	})

	r.Run(":8080")
}