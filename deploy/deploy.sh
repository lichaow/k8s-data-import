#!/bin/bash

echo "=== 部署 K8s File Sync 到 Kubernetes ==="

# 创建命名空间
echo ">>> 创建命名空间..."
kubectl apply -f k8s/namespace.yaml

# 创建 RBAC (ServiceAccount, ClusterRole, ClusterRoleBinding)
echo ">>> 创建 RBAC 权限..."
kubectl apply -f k8s/rbac.yaml

# 创建 ConfigMap
echo ">>> 创建 ConfigMap..."
kubectl apply -f k8s/configmap.yaml

# 部署应用
echo ">>> 部署应用..."
kubectl apply -f k8s/deployment.yaml

# 创建 Ingress (可选)
echo ">>> 创建 Ingress..."
kubectl apply -f k8s/ingress.yaml

echo ""
echo "=== 部署完成 ==="
echo ""
echo "查看 Pod 状态:"
echo "  kubectl -n k8s-file-sync get pods"
echo ""
echo "查看服务:"
echo "  kubectl -n k8s-file-sync get svc"

