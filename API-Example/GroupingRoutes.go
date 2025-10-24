package main

import "github.com/gin-gonic/gin"

//路由分组
func GroupingRoutes() {
	router := gin.Default()
	// Simple group: v1
	{
		//把一类接口放在同一个路径前缀下，便于管理
		v1 := router.Group("/v1")
		v1.POST("/login", loginEndpoint)  //  /v1/login → 处理 POST 请求，执行 loginEndpoint 函数
		v1.POST("/submit", submitEndpoint)
		v1.POST("/read", readEndpoint)
	}
	// Simple group: v2
	{
		v2 := router.Group("/v2")
		v2.POST("/login", loginEndpoint)
		v2.POST("/submit", submitEndpoint)
		v2.POST("/read", readEndpoint)
	}
}

func loginEndpoint(c *gin.Context) {
    
}

func submitEndpoint(c *gin.Context) {
    
}

func readEndpoint(c *gin.Context) {
    
}