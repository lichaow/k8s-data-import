package k8s

import (
	"archive/tar"
	"bytes"
	"context"
	"fmt"
	"io"
	"k8s-file-sync/internal/domain/entity"
	"k8s-file-sync/internal/domain/repository"
	"path/filepath"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/remotecommand"
)

// K8sRepositoryImpl K8s仓库实现
type K8sRepositoryImpl struct {
	client *Client
	// 限制可访问的命名空间，空列表表示全部
	allowedNamespaces []string
}

// NewK8sRepository 创建K8s仓库
// func NewK8sRepository(client *Client) repository.K8sRepository {
// 	return &K8sRepositoryImpl{client: client}
// }

// NewK8sRepository 创建K8s仓库
func NewK8sRepository(client *Client, allowedNamespaces []string) repository.K8sRepository {
	return &K8sRepositoryImpl{client: client, allowedNamespaces: allowedNamespaces}
}

// isNamespaceAllowed 检查命名空间是否在允许列表中
func (r *K8sRepositoryImpl) isNamespaceAllowed(namespace string) bool {
	if len(r.allowedNamespaces) == 0 {
		return true // 空列表表示允许全部
	}
	for _, ns := range r.allowedNamespaces {
		if ns == namespace {
			return true
		}
	}
	return false
}

// ListNamespaces 获取所有命名空间（根据配置过滤）
func (r *K8sRepositoryImpl) ListNamespaces(ctx context.Context) ([]entity.Namespace, error) {
	nsList, err := r.client.Clientset.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	// namespaces := make([]entity.Namespace, len(nsList.Items))
	// for i, ns := range nsList.Items {
	// 	namespaces[i] = entity.Namespace{
	// 		Name:   ns.Name,
	// 		Status: string(ns.Status.Phase),
	// 	}
	// }
	// 只返回允许的命名空间
	namespaces := []entity.Namespace{}
	for _, ns := range nsList.Items {
		if r.isNamespaceAllowed(ns.Name) {
			namespaces = append(namespaces, entity.Namespace{
				Name:   ns.Name,
				Status: string(ns.Status.Phase),
			})
		}
	}

	return namespaces, nil
}

// ListDeployments 获取指定命名空间下的所有Deployment
func (r *K8sRepositoryImpl) ListDeployments(ctx context.Context, namespace string) ([]entity.Deployment, error) {
	deployList, err := r.client.Clientset.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	deployments := make([]entity.Deployment, len(deployList.Items))
	for i, deploy := range deployList.Items {
		deployments[i] = entity.Deployment{
			Name:      deploy.Name,
			Namespace: deploy.Namespace,
			Replicas:  *deploy.Spec.Replicas,
			Ready:     deploy.Status.ReadyReplicas,
		}
	}

	return deployments, nil
}

// ListPods 获取指定命名空间和Deployment下的所有Pod
func (r *K8sRepositoryImpl) ListPods(ctx context.Context, namespace, deployment string) ([]entity.Pod, error) {
	// 先获取Deployment以获取selector
	deploy, err := r.client.Clientset.AppsV1().Deployments(namespace).Get(ctx, deployment, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}

	// 构建label selector
	var labelSelector []string
	for k, v := range deploy.Spec.Selector.MatchLabels {
		labelSelector = append(labelSelector, fmt.Sprintf("%s=%s", k, v))
	}

	podList, err := r.client.Clientset.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{
		LabelSelector: strings.Join(labelSelector, ","),
	})
	if err != nil {
		return nil, err
	}

	pods := make([]entity.Pod, len(podList.Items))
	for i, pod := range podList.Items {
		containers := make([]entity.Container, len(pod.Status.ContainerStatuses))
		for j, cs := range pod.Status.ContainerStatuses {
			containers[j] = entity.Container{
				Name:  cs.Name,
				Image: cs.Image,
				Ready: cs.Ready,
			}
		}

		pods[i] = entity.Pod{
			Name:       pod.Name,
			Namespace:  pod.Namespace,
			Status:     string(pod.Status.Phase),
			IP:         pod.Status.PodIP,
			Node:       pod.Spec.NodeName,
			Labels:     pod.Labels,
			Containers: containers,
			CreatedAt:  pod.CreationTimestamp.Time,
			Deployment: deployment,
		}
	}

	return pods, nil
}

// CopyFileToPod 将文件复制到Pod中
func (r *K8sRepositoryImpl) CopyFileToPod(ctx context.Context, namespace, podName, containerName string, srcReader io.Reader, destPath string) error {
	// 读取文件内容
	content, err := io.ReadAll(srcReader)
	if err != nil {
		return fmt.Errorf("读取文件内容失败: %v", err)
	}

	// 创建tar归档
	var tarBuf bytes.Buffer
	tw := tar.NewWriter(&tarBuf)

	header := &tar.Header{
		Name: filepath.Base(destPath),
		Mode: 0644,
		Size: int64(len(content)),
	}

	if err := tw.WriteHeader(header); err != nil {
		return fmt.Errorf("写入tar头失败: %v", err)
	}

	if _, err := tw.Write(content); err != nil {
		return fmt.Errorf("写入tar内容失败: %v", err)
	}

	if err := tw.Close(); err != nil {
		return fmt.Errorf("关闭tar写入器失败: %v", err)
	}

	// 使用exec在Pod中执行tar解压
	destDir := filepath.Dir(destPath)
	cmd := []string{"tar", "-xf", "-", "-C", destDir}

	req := r.client.Clientset.CoreV1().RESTClient().Post().
		Resource("pods").
		Name(podName).
		Namespace(namespace).
		SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: containerName,
			Command:   cmd,
			Stdin:     true,
			Stdout:    true,
			Stderr:    true,
		}, scheme.ParameterCodec)

	exec, err := remotecommand.NewSPDYExecutor(r.client.RestConfig, "POST", req.URL())
	if err != nil {
		return fmt.Errorf("创建执行器失败: %v", err)
	}

	var stdout, stderr bytes.Buffer
	err = exec.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdin:  &tarBuf,
		Stdout: &stdout,
		Stderr: &stderr,
	})

	if err != nil {
		return fmt.Errorf("执行命令失败: %v, stderr: %s", err, stderr.String())
	}

	return nil
}

// ExecInPod 在Pod中执行命令
func (r *K8sRepositoryImpl) ExecInPod(ctx context.Context, namespace, podName, containerName string, command []string) (string, string, error) {
	req := r.client.Clientset.CoreV1().RESTClient().Post().
		Resource("pods").
		Name(podName).
		Namespace(namespace).
		SubResource("exec").
		VersionedParams(&corev1.PodExecOptions{
			Container: containerName,
			Command:   command,
			Stdin:     false,
			Stdout:    true,
			Stderr:    true,
		}, scheme.ParameterCodec)

	exec, err := remotecommand.NewSPDYExecutor(r.client.RestConfig, "POST", req.URL())
	if err != nil {
		return "", "", fmt.Errorf("创建执行器失败: %v", err)
	}

	var stdout, stderr bytes.Buffer
	err = exec.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdout: &stdout,
		Stderr: &stderr,
	})

	if err != nil {
		return stdout.String(), stderr.String(), fmt.Errorf("执行命令失败: %v", err)
	}

	return stdout.String(), stderr.String(), nil
}
