package main

import (
	"net/http"
	"time"


	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	
)

type Booking struct {
	CheckIn time.Time `form:"check_in" binding:"required,bookabledate" time_format:"2006-01-02"`
	CheckOut time.Time `form:"check_out" binding:"required,gtfield=CheckIn" time_format:"2006-01-02"`
}

// 自定义验证函数
// bookabledate 验证给定的日期是否可预订
// 该函数用于检查一个日期是否在当前日期之后，只有未来的日期才是可预订的
// 参数:
//   f - validator.FieldLevel接口，包含待验证字段的信息
// 返回值:
//   bool - 如果日期有效且在当前日期之后返回true，否则返回false
var bookabledate validator.Func = func(f validator.FieldLevel) bool {
	// 尝试将字段值转换为time.Time类型
	data, ok := f.Field().Interface().(time.Time)
	if ok {
		// 获取当前时间并验证日期是否在今天之后
		today := time.Now()
		// 如果今天日期在给定日期之后，说明给定日期是过去的日期，不可预订
		if today.After(data){
			return false
		}
	}
	// 如果类型转换失败或者日期验证通过，返回true
	return true
}

func CustomVa() {
	router := gin.Default()

	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// 注册自定义验证函数
		v.RegisterValidation("bookabledate", bookabledate)
	}
	// Binding from query string
	router.GET("/bookable", getBookable)

	router.Run(":8080")
}

func getBookable(c *gin.Context){
	var b Booking
	//binding.Query 用于将 HTTP 请求的查询参数（URL 参数）绑定到 Go 结构体上
	if err := c.ShouldBindWith(&b, binding.Query);err == nil {
		c.JSON(http.StatusOK,gin.H{"message": "Booking dates are vaild!"})
	}else{
		c.JSON(http.StatusBadRequest,gin.H{"error": err.Error()})
	}
}