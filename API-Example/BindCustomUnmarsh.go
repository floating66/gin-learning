package main

import (
	"strings"

	"github.com/gin-gonic/gin"
)

type Birthday string

func (b *Birthday) UnmarshalParam(param string) error {
	*b = Birthday(strings.Replace(param, "-", "/", -1))
	return nil
}

// BindCustomUnmarsh 函数用于设置一个HTTP服务器，处理生日日期的自定义解析
// 使用Gin框架绑定查询参数到自定义类型
func BindCustomUnmarsh() {
	router := gin.Default()

	// 定义请求结构体，包含一个自定义的Birthday类型字段
	var request struct {
		Birthday Birthday `form:"birthday"`
	}
	
	// 注册GET路由处理函数，用于解析查询参数中的生日日期
	router.GET("/test", func(c *gin.Context) {
		_ = c.BindQuery(&request)
		c.JSON(200,request.Birthday)
	})
	
	router.Run(":8080")
}