package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

//安全JSON,使用SecureJSON可以防止XSS攻击
func SecureJSON() {
	
 	r := gin.Default()

	// You can also use your own secure json prefix
	// r.SecureJsonPrefix(")]}',\n")
	//如果给的特点数值是数组，那么会返回一个带有while(1)的JSON
   	r.GET("/someJSON", func(c *gin.Context) {
    names := []string{"lena", "austin", "foo"}
    // Will output  :   while(1);["lena","austin","foo"]
    c.SecureJSON(http.StatusOK, names)
  })

	// Listen and serve on 0.0.0.0:8080
	r.Run(":8080")
}