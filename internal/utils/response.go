package utils

import "github.com/gin-gonic/gin"

// Response is the standard JSON envelope returned by the API.
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

// OK writes a success response.
func OK(c *gin.Context, status int, message string, data interface{}) {
	c.JSON(status, Response{Success: true, Message: message, Data: data})
}

// OKMeta writes a success response with pagination metadata.
func OKMeta(c *gin.Context, status int, message string, data, meta interface{}) {
	c.JSON(status, Response{Success: true, Message: message, Data: data, Meta: meta})
}

// Fail writes an error response.
func Fail(c *gin.Context, status int, message string) {
	c.JSON(status, Response{Success: false, Message: message})
}
