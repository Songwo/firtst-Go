package router

import (
	"first-open/handler"
	"first-open/middleware"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetUpRouter() *gin.Engine {

	r := gin.Default()

	// -- 设置 CORS --
	r.Use(cors.New(cors.Config{
		//设置访问地址
		AllowOrigins: []string{"http://localhost:5173"},
		//设置允许修改
		AllowCredentials: true,
		//设置允许访问的方法
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		//设置允许访问的请求头
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		MaxAge:       12 * time.Hour, // 12小时
	}))
	// -- 设置完成 CORS --

	lip := r.Group("/lip")
	{
		lip.GET("/down", handler.GetAllList)
		lip.POST("/search", handler.SearchList)
		lip.POST("/by_status", handler.GetListsByStatus)
		lip.POST("/by_time", handler.GetListByCreateTime)
	}

	auth := r.Group("/auth")
	{
		auth.POST("/register", handler.Register)
		auth.POST("/login", handler.Login)
	}

	authorization := r.Group("/neb", middleware.AuthMiddleware())
	{
		authorization.GET("/profile", func(context *gin.Context) {
			user, _ := context.Get("user")
			context.JSON(http.StatusOK, gin.H{
				"msg":  "已经通过中间件认证",
				"data": user,
			})
		})
		authorization.GET("/profileDetail/:p-id", handler.ProfileDetail)
		authorization.DELETE("/delete/:d-id", handler.DeleteUser)
		authorization.GET("/allUsers", handler.AllUsers)
		// 代办类
		authorization.POST("/list/add", handler.CreateList)
		authorization.GET("/list/:l-id", handler.GetListById)
		authorization.PUT("/list/update", handler.UpdateList)
		authorization.DELETE("/list/:d-id", handler.DeleteList)
		authorization.POST("/list/:s-id", handler.UpdateListStatus)
		authorization.PUT("/user/:u-id", handler.UpdateUser)
		authorization.POST("/user/status", handler.UpdateUserStatus)
	}

	return r

}
