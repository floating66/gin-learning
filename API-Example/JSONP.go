package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

//使用JSONP从不同域的服务器获取数据，如果查询参数回调存在，则将回调添加到响应主体
func JSONP() {
	r := gin.Default()

	r.GET("/JSONP", func(c *gin.Context) { 
		data := gin.H{
			"foo": "bar",
		}
		c.JSONP(http.StatusOK, data)
})
	//http://localhost:8080/JSONP?callback=aa   结果返回 aa({"foo":"bar"})
	r.Run(":8080")
}
