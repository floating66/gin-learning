package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Person struct {
	Name string `form:"name"`
	Address string `form:"address"`
}

func OnlyBindQuery() {
	router := gin.Default()
	router.Any("/test", startPage)
	router.Run(":8080")
}
// ShouldBindQuery function only binds the query params and not the post data
//POST不会绑定
func startPage(c *gin.Context) { 
	var person Person
	if c.ShouldBindQuery(&person) == nil {
		log.Println("====== Only Bind Query String ======")
		log.Println("Name: ", person.Name)
		log.Println("Address: ", person.Address)
	}
	c.String(http.StatusOK, "Success")
}