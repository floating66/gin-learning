package main

import (
	"mime/multipart"
	"net/http"

	"github.com/gin-gonic/gin"
)
//通过结构体绑定获取表单数据
type ProfileForm struct {
	Name   string         `form:"name" binding:"required"`
	Avatar *multipart.FileHeader `form:"avatar" binding:"required"`

	// or for multiple files
	// Avatars []*multipart.FileHeader `form:"avatar" binding:"required"`
}

// MultipartBind 创建一个处理多部分表单数据上传的路由处理器
// 该函数设置了一个POST路由来处理用户头像上传功能

func MultipartBind() {
	router := gin.Default()

	// 注册处理/profile路径的POST请求处理器
	router.POST("/profile", func(c *gin.Context) {
		var form ProfileForm
		// 绑定请求数据到ProfileForm结构体
		if err := c.ShouldBind(&form); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		}

		// 保存上传的文件到指定位置
		if err := c.SaveUploadedFile(form.Avatar,form.Name); err != nil {
			c.String(http.StatusInternalServerError, "Failed to save uploaded file")
			return
		}

		c.String(http.StatusOK, "Uploaded successfully")
	})
	router.Run(":8080")
}