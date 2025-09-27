# 构建阶段
FROM golang:1.22 AS builder

# 设置工作目录
WORKDIR /app

# 安装必要的包
RUN apt-get update && apt-get install -y git && rm -rf /var/lib/apt/lists/*

# 复制 go mod 文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建应用 - 构建所有服务
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# 运行阶段
FROM scratch

# 复制必要的文件
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# 从构建阶段复制二进制文件
COPY --from=builder /app/main /main

# 复制配置文件
COPY --from=builder /app/deployments/configs /configs

# 暴露端口
EXPOSE 8080

# 启动应用
CMD ["/main"]

