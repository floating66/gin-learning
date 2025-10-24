package main

import (
	"github.com/gin-gonic/gin"
	"fmt"
)


// MapParam 是一个处理HTTP请求的函数，使用Gin框架实现
func MapParam() {
    // 创建一个默认的Gin路由
	router := gin.Default()
    // 注册一个POST路由，路径为"/post"
	router.POST("/post", func(c *gin.Context) {
        // 使用QueryMap方法获取URL查询参数中的ids参数，返回map类型
	    ids := c.QueryMap("ids")
        // 使用PostFormMap方法获取POST表单中的names参数，返回map类型
	    names := c.PostFormMap("names")
        // 打印输出获取到的ids和names参数
		//ids: map[a:122 b:Hello]; names: map[first:zhang second:san]
	    fmt.Printf("ids: %v; names: %v", ids, names)
	})
    // 启动HTTP服务器，监听8080端口
	router.Run(":8080")
}