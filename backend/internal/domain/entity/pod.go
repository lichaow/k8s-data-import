package entity

import "time"

// Pod 表示K8s Pod实体
type Pod struct {
	Name        string            `json:"name"`
	Namespace   string            `json:"namespace"`
	Status      string            `json:"status"`
	IP          string            `json:"ip"`
	Node        string            `json:"node"`
	Labels      map[string]string `json:"labels"`
	Containers  []Container       `json:"containers"`
	CreatedAt   time.Time         `json:"createdAt"`
	Deployment  string            `json:"deployment"`
}

// Container 表示容器
type Container struct {
	Name  string `json:"name"`
	Image string `json:"image"`
	Ready bool   `json:"ready"`
}

// Deployment 表示K8s Deployment实体
type Deployment struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Replicas  int32  `json:"replicas"`
	Ready     int32  `json:"ready"`
}

// Namespace 表示K8s Namespace实体
type Namespace struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

// FileSyncTask 文件同步任务
type FileSyncTask struct {
	ID            string    `json:"id"`
	FileName      string    `json:"fileName"`
	TargetPod     string    `json:"targetPod"`
	Namespace     string    `json:"namespace"`
	ContainerName string    `json:"containerName"`
	DestPath      string    `json:"destPath"`
	APIEndpoint   string    `json:"apiEndpoint"`
	Status        string    `json:"status"`
	Message       string    `json:"message"`
	CreatedAt     time.Time `json:"createdAt"`
	CompletedAt   time.Time `json:"completedAt"`
}

// SyncStatus 同步状态常量
const (
	SyncStatusPending   = "pending"
	SyncStatusRunning   = "running"
	SyncStatusCompleted = "completed"
	SyncStatusFailed    = "failed"
)

