package api

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// SetupRouter 设置路由
func SetupRouter(handler *Handler, mode string) *gin.Engine {
	if mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// CORS配置
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// API路由组
	api := r.Group("/api/v1")
	{
		// K8s资源
		api.GET("/namespaces", handler.GetNamespaces)
		api.GET("/namespaces/:namespace/deployments", handler.GetDeployments)
		api.GET("/namespaces/:namespace/deployments/:deployment/pods", handler.GetPods)

		// 文件同步
		api.POST("/sync", handler.SyncFileToPod)
		api.GET("/sync/history", handler.GetSyncHistory)
		api.DELETE("/sync/history", handler.ClearSyncHistory)

		// 命令执行
		api.POST("/exec", handler.ExecInPod)
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return r
}

