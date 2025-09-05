package main

import (
	"log"
	"net/http"

	"github.com/gin-demo/api/v1"
	"github.com/gin-demo/internal/model"
	"github.com/gin-demo/pkg/database"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// @title           Swagger Example API
// @version         1.0
// @description     This is a sample server celler server.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.basic  BasicAuth

// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/
func main() {
	// 初始化数据库
	database.Connect()
	
	// 自动迁移数据库模型
	if err := database.DB.AutoMigrate(&model.User{}, &model.Gift{}, &model.UserGift{}); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// 创建 Gin 路由
	router := gin.Default()
	
	// 注册 API 路由
	registerAPIRoutes(router, database.DB)

	// 启动服务器
	log.Println("Server starting on :8080")
	router.Run(":8080")
}

// registerAPIRoutes 注册 API 路由
func registerAPIRoutes(router *gin.Engine, db *gorm.DB) {
	// 创建 API 处理实例
	userAPI := v1.NewUserAPI(db)
	giftAPI := v1.NewGiftAPI(db)

	// API v1 路由组
	v1 := router.Group("/api/v1")
	{
		// 用户相关路由
		v1.POST("/user", userAPI.Create)
		v1.GET("/user/:id", userAPI.GetByID)
		v1.GET("/users", userAPI.GetAll)
		// 查询用户对应的礼品
		v1.GET("/user/:id/gifts", userAPI.GetUserGifts)
		
		// 礼品相关路由
		v1.POST("/gift", giftAPI.Create)
		v1.GET("/gift/:id", giftAPI.GetByID)
		v1.GET("/gifts", giftAPI.GetAll)
		// 查询礼品对应的用户
		v1.GET("/gift/:id/users", giftAPI.GetGiftUsers)
	}

	// 简单的路由示例
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to Gin+GORM Demo",
		})
	})
}