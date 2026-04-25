package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func HandleName(c *gin.Context) {
	name := c.Query("name") // mengambil query parameter "name" dari URL

	c.JSON(http.StatusOK, gin.H{
		"status": http.StatusOK,
		"name":   name,
	})
}

func AddressById(c *gin.Context) {
	id := c.Param("id") // mengambil parameter "id" dari URL

	c.JSON(http.StatusOK, gin.H{
		"status": http.StatusOK,
		"data": gin.H{
			"id":      id,
			"name":    "John Doe",
			"address": "123 Main St, Anytown, USA",
			"phone":   "555-1234",
		},
	})
}

func HandleBody(c *gin.Context) {
	var requestBody struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	if err := c.ShouldBindJSON(&requestBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"success": false,
			"message": "Invalid request body",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"success": true,
		"message": "Request body received successfully",
		"data":    requestBody,
	})
}
