package api

import (
	"k8s-file-sync/internal/application"
	"k8s-file-sync/internal/interfaces/dto"
	"k8s-file-sync/pkg/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler API处理器
type Handler struct {
	k8sAppService *application.K8sAppService
}

// NewHandler 创建处理器
func NewHandler(k8sAppService *application.K8sAppService) *Handler {
	return &Handler{
		k8sAppService: k8sAppService,
	}
}

// GetNamespaces 获取命名空间列表
// @Summary 获取命名空间列表
// @Tags K8s
// @Success 200 {object} dto.Response
// @Router /api/v1/namespaces [get]
func (h *Handler) GetNamespaces(c *gin.Context) {
	namespaces, err := h.k8sAppService.GetNamespaces(c.Request.Context())
	if err != nil {
		logger.Errorf("获取命名空间失败: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(namespaces))
}

// GetDeployments 获取Deployment列表
// @Summary 获取Deployment列表
// @Tags K8s
// @Param namespace path string true "命名空间"
// @Success 200 {object} dto.Response
// @Router /api/v1/namespaces/{namespace}/deployments [get]
func (h *Handler) GetDeployments(c *gin.Context) {
	namespace := c.Param("namespace")
	deployments, err := h.k8sAppService.GetDeployments(c.Request.Context(), namespace)
	if err != nil {
		logger.Errorf("获取Deployment失败: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(deployments))
}

// GetPods 获取Pod列表
// @Summary 获取Pod列表
// @Tags K8s
// @Param namespace path string true "命名空间"
// @Param deployment path string true "Deployment名称"
// @Success 200 {object} dto.Response
// @Router /api/v1/namespaces/{namespace}/deployments/{deployment}/pods [get]
func (h *Handler) GetPods(c *gin.Context) {
	namespace := c.Param("namespace")
	deployment := c.Param("deployment")

	pods, err := h.k8sAppService.GetPods(c.Request.Context(), namespace, deployment)
	if err != nil {
		logger.Errorf("获取Pod失败: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error(500, err.Error()))
		return
	}
	c.JSON(http.StatusOK, dto.Success(pods))
}

// SyncFileToPod 同步文件到Pod
// @Summary 同步文件到Pod并调用API
// @Tags FileSy nc
// @Accept multipart/form-data
// @Param namespace formData string true "命名空间"
// @Param podName formData string true "Pod名称"
// @Param containerName formData string false "容器名称"
// @Param destPath formData string true "目标路径"
// @Param apiEndpoint formData string true "API端点"
// @Param file formData file true "文件"
// @Success 200 {object} dto.Response
// @Router /api/v1/sync [post]
func (h *Handler) SyncFileToPod(c *gin.Context) {
	var req application.SyncFileToPodRequest

	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "参数错误: "+err.Error()))
		return
	}

	task, err := h.k8sAppService.SyncFileToPod(c.Request.Context(), &req)
	if err != nil {
		logger.Errorf("文件同步失败: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, dto.Success(task))
}

// GetSyncHistory 获取同步历史记录
// @Summary 获取同步历史记录
// @Tags FileSync
// @Success 200 {object} dto.Response
// @Router /api/v1/sync/history [get]
func (h *Handler) GetSyncHistory(c *gin.Context) {
	history := h.k8sAppService.GetSyncHistory()
	c.JSON(http.StatusOK, dto.Success(history))
}

// ClearSyncHistory 清空同步历史记录
// @Summary 清空同步历史记录
// @Tags FileSync
// @Success 200 {object} dto.Response
// @Router /api/v1/sync/history [delete]
func (h *Handler) ClearSyncHistory(c *gin.Context) {
	h.k8sAppService.ClearSyncHistory()
	c.JSON(http.StatusOK, dto.Success(nil))
}

// ExecRequest 执行命令请求
type ExecRequest struct {
	Namespace     string   `json:"namespace" binding:"required"`
	PodName       string   `json:"podName" binding:"required"`
	ContainerName string   `json:"containerName"`
	Command       []string `json:"command" binding:"required"`
}

// ExecInPod 在Pod中执行命令
// @Summary 在Pod中执行命令
// @Tags K8s
// @Accept json
// @Param request body ExecRequest true "执行请求"
// @Success 200 {object} dto.Response
// @Router /api/v1/exec [post]
func (h *Handler) ExecInPod(c *gin.Context) {
	var req ExecRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.Error(400, "参数错误: "+err.Error()))
		return
	}

	stdout, stderr, err := h.k8sAppService.ExecInPod(
		c.Request.Context(),
		req.Namespace,
		req.PodName,
		req.ContainerName,
		req.Command,
	)

	if err != nil {
		logger.Errorf("执行命令失败: %v", err)
		c.JSON(http.StatusInternalServerError, dto.Error(500, err.Error()))
		return
	}

	c.JSON(http.StatusOK, dto.Success(gin.H{
		"stdout": stdout,
		"stderr": stderr,
	}))
}

