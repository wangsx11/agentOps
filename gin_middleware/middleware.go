package middleware

import (
	"github.com/gin-gonic/gin"
)

// CORSMiddleware 处理CORS跨域请求
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// ResponseMiddleware 统一响应格式中间件
func ResponseMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 获取响应数据
		var message string
		var data interface{}

		// 检查是否有错误
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			message = err.Error()
		} else {
			message = "OK"
			// 获取处理器设置的响应数据
			if value, exists := c.Get("response_data"); exists {
				data = value
			}
		}

		c.JSON(200, gin.H{
			"message": message,
			"data":    data,
		})
	}
}
