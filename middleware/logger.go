package middleware

import (
	"gin-future/logger"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next() // proses request
		// setelah request selesai, catat log
		latency := time.Since(start)    // waktu proses request
		statusCode := c.Writer.Status() // status code response

		// tentukan level log berdasarkan status code
		fields := []zap.Field{
			zap.String("method", c.Request.Method),          // contoh: GET, POST
			zap.String("path", c.Request.URL.Path),          // contoh: /api/v1/users
			zap.Int("status", statusCode),                   // contoh: 200, 404, 500
			zap.String("ip", c.ClientIP()),                  // contoh: 127.0.0.1
			zap.Duration("latency", latency),                // contoh: 150ms
			zap.String("user_agent", c.Request.UserAgent()), // contoh: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/90.0.4430.93 Safari/537.36
		}

		if statusCode >= 500 {
			logger.Error("Internal Server Error", fields...)
		} else if statusCode >= 400 {
			logger.Warn("Client Error", fields...)
		} else {
			logger.Info("Request processed", fields...)
		}
	}
}
