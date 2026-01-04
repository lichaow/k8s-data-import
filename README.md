# K8s 文件同步管理系统

一个基于 Go (DDD架构) + Vue 3 的 Kubernetes 文件同步管理工具，支持浏览 K8s 资源、上传文件到 Pod 并调用内部 API。

## 功能特性

- 🔍 浏览 K8s 集群中的 Namespace、Deployment、Pod 资源
- 📤 上传文件到指定 Pod 容器
- 🚀 在 Pod 内执行 curl 命令调用 API
- 📊 同步历史记录查看
- 🎨 现代化暗色主题 UI

## 项目结构

```
dataUpdate/
├── backend/                    # Go 后端 (DDD架构)
│   ├── cmd/
│   │   └── server/            # 程序入口
│   ├── internal/
│   │   ├── domain/            # 领域层
│   │   │   ├── entity/        # 实体
│   │   │   ├── repository/    # 仓库接口
│   │   │   └── service/       # 领域服务
│   │   ├── application/       # 应用层
│   │   ├── infrastructure/    # 基础设施层
│   │   │   └── k8s/          # K8s客户端实现
│   │   └── interfaces/        # 接口层
│   │       ├── api/          # HTTP处理器
│   │       └── dto/          # 数据传输对象
│   ├── pkg/                   # 公共包
│   │   ├── config/           # 配置
│   │   └── logger/           # 日志
│   ├── config.yaml           # 配置文件
│   └── go.mod
│
└── frontend/                  # Vue 3 前端
    ├── src/
    │   ├── api/              # API 接口
    │   ├── assets/           # 样式资源
    │   ├── components/       # 组件
    │   ├── router/           # 路由
    │   ├── store/            # Pinia 状态管理
    │   └── views/            # 页面视图
    ├── package.json
    └── vite.config.js
```

## 快速开始

### 后端

```bash
cd backend

# 下载依赖
go mod tidy

# 运行服务 (确保 ~/.kube/config 存在)
go run cmd/server/main.go
```

后端服务将在 `http://localhost:8080` 启动。

### 前端

```bash
cd frontend

# 安装依赖
npm install

# 开发模式运行
npm run dev
```

前端将在 `http://localhost:3000` 启动。

## API 接口

### K8s 资源

| 方法 | 路径 | 描述 |
|------|------|------|
| GET | `/api/v1/namespaces` | 获取命名空间列表 |
| GET | `/api/v1/namespaces/:namespace/deployments` | 获取 Deployment 列表 |
| GET | `/api/v1/namespaces/:namespace/deployments/:deployment/pods` | 获取 Pod 列表 |

### 文件同步

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | `/api/v1/sync` | 同步文件到 Pod 并调用 API |

**请求参数 (multipart/form-data):**

| 参数 | 类型 | 必填 | 描述 |
|------|------|------|------|
| namespace | string | 是 | 命名空间 |
| podName | string | 是 | Pod 名称 |
| containerName | string | 否 | 容器名称 |
| destPath | string | 是 | 目标路径 (如 /app) |
| apiEndpoint | string | 是 | 要调用的 API 端点 |
| file | file | 是 | 要上传的文件 |

### 命令执行

| 方法 | 路径 | 描述 |
|------|------|------|
| POST | `/api/v1/exec` | 在 Pod 中执行命令 |

## 配置

### 后端配置 (config.yaml)

```yaml
server:
  port: "8080"
  mode: "debug"  # debug 或 release

kubernetes:
  inCluster: false  # 集群内运行设为 true
  kubeConfig: ""    # 留空使用默认 ~/.kube/config
```

## 使用示例

### 通过 curl 调用 API

```bash
# 同步文件到 Pod
curl -X POST http://localhost:8080/api/v1/sync \
  -F "namespace=seame-master" \
  -F "podName=seame-admin-569fc4dd96-4l4mx" \
  -F "containerName=seame-admin" \
  -F "destPath=/app" \
  -F "apiEndpoint=http://localhost:20255/inApi/v1/class-tag/upload" \
  -F "file=@/path/to/your/file.xlsx"
```

这相当于执行:
```bash
# 1. 复制文件到 Pod
kubectl -n seame-master cp ~/Desktop/file.xlsx seame-admin-569fc4dd96-4l4mx:/app/file.xlsx

# 2. 在 Pod 中执行 curl
kubectl -n seame-master exec seame-admin-569fc4dd96-4l4mx -- \
  curl -X POST "http://localhost:20255/inApi/v1/class-tag/upload" \
  -F "file=@/app/file.xlsx"
```

## 技术栈

### 后端
- Go 1.21+
- Gin (Web框架)
- client-go (K8s客户端)
- Viper (配置管理)
- Zap (日志)

### 前端
- Vue 3 + Composition API
- Vite (构建工具)
- Pinia (状态管理)
- Element Plus (UI组件库)
- Axios (HTTP客户端)
- SCSS (样式)

## 许可证

MIT License

