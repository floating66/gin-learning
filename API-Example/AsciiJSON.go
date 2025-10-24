package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ASciiJSON 使用AsciiJSON生成JSON响应
func ASciiJSON() {
  r := gin.Default()

  // 定义GET路由/someJSON，返回Ascii编码的JSON数据
  r.GET("/someJSON", func(c *gin.Context) {
    data := gin.H{
      "lang": "GO语言",
      "tag":  "<br>",
    }

    // 将包含非ASCII字符的数据转换为ASCII编码的JSON格式并返回
    // 输出结果: {"lang":"GO\u8bed\u8a00","tag":"\u003cbr\u003e"}
    c.AsciiJSON(http.StatusOK, data)
  })

  // 启动HTTP服务器，监听并服务于0.0.0.0:8080
  r.Run(":8080")

}