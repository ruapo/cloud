package main

import (
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
	"log"

	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Printf("No .env file found")
	}
}
func main() {
	config.LoadConfig() //初始化配置

	//初始化数据库
	if err := database.initDB(); err != nil {
		log.Fatal("Failed to initialize database", err)
	}
	defer database.CloseDB()

	//创建gin
	r := gin.Default()

	store := cookie.NewStore([]byte(config.AppConfig.Security.SessionSecret))
	r.Use(sessions.Sessions("mysession", store))

	//中间间
	r.Use(middleware.CORS())

	//路由

	api := r.Group("/api")
	{
		//获取验证码
		api.GET("/captcha", handlers.GenerateCaptcha)

		// 注册
		api.POST("/register", middleware.RateLimit(5, 60), handlers.Register)

		// 登录
		api.POST("/login", middleware.RateLimit(5, 60), handlers.Login)

		// 登出
		api.POST("/logout", handlers.Logout)

		// 用户信息
		api.GET("/user", handlers.GetUserInfo)

		// 检查手机号是否已注册
		api.GET("/check-mobile/:mobile", handlers.CheckMobile)
	}
}
