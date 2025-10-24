package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func SkipLog() {
	router := gin.New()

	//表示跳过路径为/v1/test的日志记录
	loggerConfig := gin.LoggerConfig{SkipPaths: []string{"/v1/test"}}

	//状态码小于 500（也就是不是服务器内部错误），就返回 true，跳过日志。
	// 只有状态码 >= 500 的请求才会被记录日志。
	loggerConfig.Skip = func(c *gin.Context) bool {
	    return c.Writer.Status() < http.StatusInternalServerError
	}

	router.Use(gin.LoggerWithConfig(loggerConfig))
	router.Use(gin.Recovery())

	router.GET("/v1/test", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello, World!")
	})

	router.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")    //状态码小于 500，跳过日志
	})

	router.GET("/data", func(c *gin.Context) {
		c.Status(http.StatusNotImplemented)
	})

	router.Run(":8080")
}