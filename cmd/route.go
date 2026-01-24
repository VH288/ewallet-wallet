package cmd

import "github.com/gin-gonic/gin"

func route(r *gin.Engine, dependency Dependency) {
	r.GET("/health", dependency.HealthcheckAPI.HealthcheckHandlerHTTP)

	walletV1 := r.Group("/wallet/v1")
	walletV1.POST("/create", dependency.WalletAPI.Create)
	walletV1.PUT("/credit", dependency.MiddlewareValidateAuth, dependency.WalletAPI.CreditBalance)
}
