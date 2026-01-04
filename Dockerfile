# ============ 阶段1: 构建前端 ============
FROM node:20-alpine AS frontend-builder

WORKDIR /app/frontend

# 复制 package 文件
COPY frontend/package*.json ./

# 安装依赖
RUN npm ci

# 复制前端源代码
COPY frontend/ .

# 构建前端
RUN npm run build

# ============ 阶段2: 构建后端 ============
FROM golang:1.21-alpine AS backend-builder

WORKDIR /app

# 安装必要工具
RUN apk add --no-cache git ca-certificates

# 复制 go.mod 和 go.sum
COPY backend/go.mod backend/go.sum ./

# 下载依赖
RUN go mod download

# 复制后端源代码
COPY backend/ .

# 构建后端
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/server ./cmd/server

# ============ 阶段3: 最终运行镜像 ============
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

ENV TZ=Asia/Shanghai

WORKDIR /app

# 复制后端二进制
COPY --from=backend-builder /app/server .
COPY --from=backend-builder /app/config.yaml .

# 复制前端静态文件
COPY --from=frontend-builder /app/frontend/dist ./static

# 暴露端口
EXPOSE 8080

CMD ["./server"]

