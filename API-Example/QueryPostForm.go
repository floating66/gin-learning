package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
)

func QueryPostForm() {
	router := gin.Default()
	router.POST("/post", func(c *gin.Context) {
		// 查询，在url中输入参数
	    id := c.Query("id")
		page := c.DefaultQuery("page", "0")
		name := c.PostForm("name")
		message := c.PostForm("message")
		//命令行输出  id: 1234; page: 2; name: lisi; message: Hello
		fmt.Printf("id: %s; page: %s; name: %s; message: %s", id, page, name, message)
	})
	router.Run(":8080")
}