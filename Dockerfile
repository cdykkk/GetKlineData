# 第一阶段：编译
FROM golang:1.20-alpine AS builder

# 设置工作目录
WORKDIR /app

# 复制go.mod和go.sum文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制所有源代码
COPY . .

# 编译项目
RUN CGO_ENABLED=0 GOOS=linux go build -o coindata ./cmd/coindata

# 第二阶段：运行
FROM alpine:latest

# 设置工作目录
WORKDIR /app

# 复制编译后的可执行文件
COPY --from=builder /app/coindata .

# 复制配置文件
COPY configs/config.json ./configs/

# 安装tzdata，用于正确处理时区
RUN apk add --no-cache tzdata

# 设置时区为Asia/Shanghai
ENV TZ=Asia/Shanghai

# 运行应用
CMD ["./coindata"]