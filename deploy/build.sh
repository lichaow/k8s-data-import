#!/bin/bash

# 镜像仓库地址 - 请修改为你的镜像仓库
REGISTRY="your-registry"
VERSION="${1:-latest}"

echo "=== 构建 K8s File Sync 镜像 ==="
echo "Registry: $REGISTRY"
echo "Version: $VERSION"

# 在项目根目录构建
cd ..

echo ""
echo ">>> 构建镜像..."
docker build -t ${REGISTRY}/k8s-file-sync:${VERSION} .

echo ""
echo "=== 构建完成 ==="
echo ""
echo "推送镜像:"
echo "  docker push ${REGISTRY}/k8s-file-sync:${VERSION}"

