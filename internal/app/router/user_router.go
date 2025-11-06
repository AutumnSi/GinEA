package router

import (
	"github.com/gin-gonic/gin"
)

func InitUserRouter(router *gin.Engine) {
	// todo 添加对应的controller
	router.POST("/user/login")
	router.POST("/user/register")
	router.GET("/user/info")
}
