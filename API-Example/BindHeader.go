package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

type Header struct {
	Name string `header:"name"`
	Age  int    `header:"age"`
}

func BindHeader() {
	router := gin.Default()

	h := Header{}

	router.GET("/",func(ctx *gin.Context) {
		if err := ctx.ShouldBindHeader(&h); err != nil {
			ctx.JSON(400, gin.H{"error": err.Error()})
		}
		fmt.Printf("%#v\n", h)
		ctx.JSON(200, gin.H{"name": h.Name, "age": h.Age})
	})
	router.Run(":8080")
}