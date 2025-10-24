package main

import (
  "github.com/gin-gonic/gin"
  "net/http"
)

func QueryParam() {
  router := gin.Default()

  // Query string parameters are parsed using the existing underlying request object.
  // The request responds to a URL matching: /welcome?firstname=Jane&lastname=Doe
  router.GET("/welcome",func(c *gin.Context) {
	firstName := c.DefaultQuery("firstname", "Guest")
	lastName := c.Query("lastname")  // 相当于 c.Request.URL.Query().Get("lastname")

	c.String(http.StatusOK, "Hello %s %s", firstName, lastName)
  })
  router.Run(":8080")
}