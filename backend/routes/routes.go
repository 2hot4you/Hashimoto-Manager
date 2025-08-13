package routes

import (
	"healthy-backend/controllers"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes() *gin.Engine {
	r := gin.Default()

	// 配置CORS中间件
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:3000", "http://localhost:5173", "http://127.0.0.1:3000", "http://127.0.0.1:5173"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(config))

	// API路由组
	api := r.Group("/api/v1")
	{
		// 甲功检查记录相关路由
		thyroid := api.Group("/thyroid")
		{
			thyroid.POST("/tests", controllers.CreateThyroidTest)        // 创建检查记录
			thyroid.GET("/tests", controllers.GetThyroidTests)           // 获取检查记录列表
			thyroid.GET("/tests/:id", controllers.GetThyroidTest)        // 获取单个检查记录
			thyroid.PUT("/tests/:id", controllers.UpdateThyroidTest)     // 更新检查记录
			thyroid.DELETE("/tests/:id", controllers.DeleteThyroidTest)  // 删除检查记录
			thyroid.GET("/references", controllers.GetThyroidReferences) // 获取参考范围
			thyroid.GET("/trends", controllers.GetThyroidTrends)         // 获取趋势数据
		}
	}

	// 健康检查路由
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "甲功七项可视化工具后端服务运行正常",
		})
	})

	return r
}
