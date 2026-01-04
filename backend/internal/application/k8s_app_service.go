package application

import (
	"context"
	"k8s-file-sync/internal/domain/entity"
	"k8s-file-sync/internal/domain/repository"
	"k8s-file-sync/internal/domain/service"
	"k8s-file-sync/internal/infrastructure/persistence"
	"mime/multipart"
)

// K8sAppService K8s应用服务
type K8sAppService struct {
	k8sRepo         repository.K8sRepository
	fileSyncService *service.FileSyncService
	historyStore    *persistence.SyncHistoryStore
}

// NewK8sAppService 创建K8s应用服务
func NewK8sAppService(k8sRepo repository.K8sRepository) *K8sAppService {
	return &K8sAppService{
		k8sRepo:         k8sRepo,
		fileSyncService: service.NewFileSyncService(k8sRepo),
		historyStore:    persistence.GetSyncHistoryStore(),
	}
}

// GetNamespaces 获取命名空间列表
func (s *K8sAppService) GetNamespaces(ctx context.Context) ([]entity.Namespace, error) {
	return s.k8sRepo.ListNamespaces(ctx)
}

// GetDeployments 获取Deployment列表
func (s *K8sAppService) GetDeployments(ctx context.Context, namespace string) ([]entity.Deployment, error) {
	return s.k8sRepo.ListDeployments(ctx, namespace)
}

// GetPods 获取Pod列表
func (s *K8sAppService) GetPods(ctx context.Context, namespace, deployment string) ([]entity.Pod, error) {
	return s.k8sRepo.ListPods(ctx, namespace, deployment)
}

// SyncFileToPodRequest 文件同步请求
type SyncFileToPodRequest struct {
	Namespace     string                `form:"namespace" binding:"required"`
	PodName       string                `form:"podName" binding:"required"`
	ContainerName string                `form:"containerName"`
	DestPath      string                `form:"destPath" binding:"required"`
	APIEndpoint   string                `form:"apiEndpoint" binding:"required"`
	File          *multipart.FileHeader `form:"file" binding:"required"`
}

// SyncFileToPod 同步文件到Pod
func (s *K8sAppService) SyncFileToPod(ctx context.Context, req *SyncFileToPodRequest) (*entity.FileSyncTask, error) {
	file, err := req.File.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	task, err := s.fileSyncService.SyncFileAndExecuteAPI(
		ctx,
		req.Namespace,
		req.PodName,
		req.ContainerName,
		file,
		req.File.Filename,
		req.DestPath,
		req.APIEndpoint,
	)

	// 保存同步记录（无论成功失败都保存）
	if task != nil {
		s.historyStore.Add(task)
	}

	return task, err
}

// GetSyncHistory 获取同步历史记录
func (s *K8sAppService) GetSyncHistory() []*entity.FileSyncTask {
	return s.historyStore.GetAll()
}

// ClearSyncHistory 清空同步历史记录
func (s *K8sAppService) ClearSyncHistory() {
	s.historyStore.Clear()
}

// ExecInPod 在Pod中执行命令
func (s *K8sAppService) ExecInPod(ctx context.Context, namespace, podName, containerName string, command []string) (string, string, error) {
	return s.k8sRepo.ExecInPod(ctx, namespace, podName, containerName, command)
}

