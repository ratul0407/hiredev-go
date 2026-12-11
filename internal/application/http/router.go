package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Server(Port string) {
	router := gin.Default()
	router.SetTrustedProxies(nil)
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Pong",
		})
	})
	router.Run(":" + Port)
}
