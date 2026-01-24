package cmd

import (
	"net/http"

	"ewallet-wallet/external"
	"ewallet-wallet/helpers"

	"github.com/gin-gonic/gin"
)

func (d *Dependency) MiddlewareValidateAuth(c *gin.Context) {
	log := helpers.Logger

	auth := c.Request.Header.Get("Authorization")

	if auth == "" {
		log.Println("authorization empty")
		helpers.SendResponseHTTP(c, http.StatusUnauthorized, "unauthorized", nil)
		c.Abort()
		return
	}

	tokenData, err := external.ValidateToken(c.Request.Context(), auth)
	if err != nil {
		log.Error(err)
		helpers.SendResponseHTTP(c, http.StatusUnauthorized, "unauthorized", nil)
		c.Abort()
		return
	}

	c.Set("token", tokenData)
	c.Next()
}
