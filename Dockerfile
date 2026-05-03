# 第一阶段：构建阶段
FROM golang:1.24-alpine AS builder

# 设置工作目录
WORKDIR /app

# 拷贝所有代码文件
COPY . .

# 下载依赖
RUN go mod download

# 编译生成可执行文件
RUN go build -o server ./cmd/server

# 第二阶段：运行阶段
FROM alpine:latest

# 设置工作目录
WORKDIR /app

# 从构建阶段拷贝编译好的二进制文件
COPY --from=builder /app/server .

# 暴露 8080 端口
EXPOSE 8080

# 启动核心服务
CMD ["./server"]
