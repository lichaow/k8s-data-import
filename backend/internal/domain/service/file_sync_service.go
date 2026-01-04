package service

import (
	"context"
	"fmt"
	"io"
	"k8s-file-sync/internal/domain/entity"
	"k8s-file-sync/internal/domain/repository"
	"k8s-file-sync/pkg/logger"
	"time"

	"github.com/google/uuid"
)

// FileSyncService 文件同步领域服务
type FileSyncService struct {
	k8sRepo repository.K8sRepository
}

// NewFileSyncService 创建文件同步服务
func NewFileSyncService(k8sRepo repository.K8sRepository) *FileSyncService {
	return &FileSyncService{
		k8sRepo: k8sRepo,
	}
}

// SyncFileAndExecuteAPI 同步文件到Pod并执行API调用
func (s *FileSyncService) SyncFileAndExecuteAPI(
	ctx context.Context,
	namespace, podName, containerName string,
	fileReader io.Reader,
	fileName, destPath, apiEndpoint string,
) (*entity.FileSyncTask, error) {
	task := &entity.FileSyncTask{
		ID:            uuid.New().String(),
		FileName:      fileName,
		TargetPod:     podName,
		Namespace:     namespace,
		ContainerName: containerName,
		DestPath:      destPath,
		APIEndpoint:   apiEndpoint,
		Status:        entity.SyncStatusRunning,
		CreatedAt:     time.Now(),
	}

	// 1. 复制文件到Pod
	fullDestPath := fmt.Sprintf("%s/%s", destPath, fileName)
	if err := s.k8sRepo.CopyFileToPod(ctx, namespace, podName, containerName, fileReader, fullDestPath); err != nil {
		task.Status = entity.SyncStatusFailed
		task.Message = fmt.Sprintf("文件复制失败: %v", err)
		logger.Errorf("文件复制失败: %v", err)
		return task, err
	}

	logger.Infof("文件已复制到Pod: %s:%s", podName, fullDestPath)

	// 2. 在Pod中执行curl命令调用API
	curlCmd := []string{
		"curl", "-X", "POST", apiEndpoint,
		"-F", fmt.Sprintf("file=@%s", fullDestPath),
	}

	stdout, stderr, err := s.k8sRepo.ExecInPod(ctx, namespace, podName, containerName, curlCmd)
	if err != nil {
		task.Status = entity.SyncStatusFailed
		task.Message = fmt.Sprintf("API调用失败: %v, stderr: %s", err, stderr)
		logger.Errorf("API调用失败: %v", err)
		return task, err
	}

	task.Status = entity.SyncStatusCompleted
	task.Message = fmt.Sprintf("同步成功, API响应: %s", stdout)
	task.CompletedAt = time.Now()

	logger.Infof("文件同步完成: %s", task.Message)
	return task, nil
}

