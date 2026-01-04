package main

import (
	"fmt"
	"k8s-file-sync/internal/application"
	"k8s-file-sync/internal/infrastructure/k8s"
	"k8s-file-sync/internal/interfaces/api"
	"k8s-file-sync/pkg/config"
	"k8s-file-sync/pkg/logger"
)

func main() {
	// 加载配置
	cfg, err := config.Load()
	if err != nil {
		panic(fmt.Sprintf("加载配置失败: %v", err))
	}

	// 初始化日志
	logger.Init(cfg.Server.Mode)
	logger.Info("K8s文件同步服务启动中...")

	// 初始化K8s客户端
	k8sClient, err := k8s.NewClient(cfg.Kubernetes.InCluster, cfg.Kubernetes.KubeConfig)
	if err != nil {
		logger.Fatalf("初始化K8s客户端失败: %v", err)
	}
	logger.Info("K8s客户端初始化成功")

	// 初始化仓库
	//k8sRepo := k8s.NewK8sRepository(k8sClient)
	k8sRepo := k8s.NewK8sRepository(k8sClient, cfg.Kubernetes.AllowedNamespaces)
	if len(cfg.Kubernetes.AllowedNamespaces) > 0 {
		logger.Infof("限制访问的命名空间: %v", cfg.Kubernetes.AllowedNamespaces)
	}

	// 初始化应用服务
	k8sAppService := application.NewK8sAppService(k8sRepo)

	// 初始化API处理器
	handler := api.NewHandler(k8sAppService)

	// 设置路由
	router := api.SetupRouter(handler, cfg.Server.Mode)

	// 启动服务器
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	logger.Infof("服务启动在 %s", addr)
	if err := router.Run(addr); err != nil {
		logger.Fatalf("服务启动失败: %v", err)
	}
}
