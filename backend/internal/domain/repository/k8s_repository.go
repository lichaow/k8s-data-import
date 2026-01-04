package repository

import (
	"context"
	"io"
	"k8s-file-sync/internal/domain/entity"
)

// K8sRepository K8s资源仓库接口
type K8sRepository interface {
	// ListNamespaces 获取所有命名空间
	ListNamespaces(ctx context.Context) ([]entity.Namespace, error)

	// ListDeployments 获取指定命名空间下的所有Deployment
	ListDeployments(ctx context.Context, namespace string) ([]entity.Deployment, error)

	// ListPods 获取指定命名空间和Deployment下的所有Pod
	ListPods(ctx context.Context, namespace, deployment string) ([]entity.Pod, error)

	// CopyFileToPod 将文件复制到Pod中
	CopyFileToPod(ctx context.Context, namespace, podName, containerName string, srcReader io.Reader, destPath string) error

	// ExecInPod 在Pod中执行命令
	ExecInPod(ctx context.Context, namespace, podName, containerName string, command []string) (string, string, error)
}

