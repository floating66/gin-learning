package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	
)

type Person1 struct {
  Name       string    `form:"name"`
  Address    string    `form:"address"`
  Birthday   time.Time `form:"birthday" time_format:"2006-01-02" time_utc:"1"`
  CreateTime time.Time `form:"createTime" time_format:"unixNano"`
  UnixTime   time.Time `form:"unixTime" time_format:"unix"`
  UnixMilliTime   time.Time `form:"unixMilliTime" time_format:"unixmilli"`
  UnixMicroTime   time.Time `form:"unixMicroTime" time_format:"uNiXmIcRo"` // case does not matter for "unix*" time formats
}

func BindQSorPostData() {
	router := gin.Default()
	router.Any("/test", startPage1)
}

func startPage1(c *gin.Context) { 
	var person Person1
	if c.ShouldBind(&person) == nil {
		log.Println(person.Name)
		log.Println(person.Address)
		log.Println(person.Birthday)
		log.Println(person.CreateTime)
		log.Println(person.UnixTime)
		log.Println(person.UnixMilliTime)
		log.Println(person.UnixMicroTime)
	}
	c.String(http.StatusOK, "Success")
}