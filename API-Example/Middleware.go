package main

import "github.com/gin-gonic/gin"

func Middleware() {
	r := gin.New()

	r.Use(gin.Logger())

	r.Use(gin.Recovery())

	//MyBenchLogger() → 中间件函数  可以创建多个中间件函数(比如权限检查、请求限流)
	//benchEndpoint → 处理函数   实际响应客户端请求的函数
	r.GET("/benchmark",MyBenchLogger(), benchEndpoint)

	 // authorized := r.Group("/", AuthRequired())   在创建分组时直接加中间件
	 // same as:
	authorized := r.Group("/")   //先创建分组，再给分组加中间件
	// 访问 authorized 下的任意接口时，都会先执行 AuthRequired()
	authorized.Use(AuthRequired())
	{
		authorized.POST("/login", loginEndpoint)
		authorized.POST("/submit", submitEndpoint)
		authorized.POST("/read", readEndpoint)

		// testing 分组是 authorized 的子分组,访问 /testing/analytics 也会先执行 AuthRequired()
		testing := authorized.Group("testing")
		testing.GET("/analytics", analyticsEndpoint)
	}
}

func AuthRequired() gin.HandlerFunc {
    return func(c *gin.Context) {
        // do something
    }
}

func MyBenchLogger() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()
        // do something
    }
}


func benchEndpoint(c *gin.Context) {
    
}

func analyticsEndpoint(c *gin.Context) {
    
}