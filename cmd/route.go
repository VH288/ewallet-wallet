package cmd

import "github.com/gin-gonic/gin"

func route(r *gin.Engine, dependency Dependency) {
	r.GET("/health", dependency.HealthcheckAPI.HealthcheckHandlerHTTP)

	walletV1 := r.Group("/wallet/v1")
	walletV1.POST("/create", dependency.WalletAPI.Create)
	walletV1.PUT("/balance/credit", dependency.MiddlewareValidateAuth, dependency.WalletAPI.CreditBalance)
	walletV1.PUT("/balance/debit", dependency.MiddlewareValidateAuth, dependency.WalletAPI.DebitBalance)
	walletV1.GET("/balance", dependency.MiddlewareValidateAuth, dependency.WalletAPI.GetBalance)
	walletV1.GET("/history", dependency.MiddlewareValidateAuth, dependency.WalletAPI.GetWalletHistory)
}
