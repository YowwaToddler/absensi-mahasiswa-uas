package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthRequired mengecek apakah dosen sudah login melalui Cookie browser
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := c.Cookie("user_id")
		if err != nil || userID == "" {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}
		c.Next()
	}
}