package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	
)
//XML, JSON, YAML, TOML and ProtoBuf rendering
func Rendering() {
	router := gin.Default()
	//使用gin.H
	router.GET("/test1", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "hello world"})
	})

	//使用结构体
	type msg struct {
		Name string `json:"name"`
		Message string
	}
	var message msg
	message.Name = "hello"
	message.Message = "world"
	router.GET("/test2", func(c *gin.Context) {
		c.JSON(http.StatusOK, message)
	})

	//使用XML
	router.GET("/test3", func(c *gin.Context) {
		c.XML(http.StatusOK, gin.H{"message": "hello world","status": http.StatusOK})
	})

	//使用YAML
	router.GET("/test4", func(c *gin.Context) {
		c.YAML(http.StatusOK, gin.H{"message": "hello world","status": http.StatusOK})
	})

	//使用TOML
	router.GET("/test5", func(c *gin.Context) {
		c.TOML(http.StatusOK, gin.H{"message": "hello world","status": http.StatusOK})
	})
	
	//使用ProtoBuf
	// router.GET("/someProtoBuf", func(c *gin.Context) {
    // reps := []int64{int64(1), int64(2)}
    // label := "test"
    // // The specific definition of protobuf is written in the testdata/protoexample file.
    // data := &protoexample.Test{
    //   Label: &label,
    //   Reps:  reps,
    // }
    // Note that data becomes binary data in the response
    // Will output protoexample.Test protobuf serialized data
    // c.ProtoBuf(http.StatusOK, data)
	//   })

	router.Run(":8080")
}