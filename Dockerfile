# 多阶段构建：bookworm builder + alpine runtime，与本地 Go 1.26.3 工具链一致。
FROM docker.m.daocloud.io/library/golang:1.26.3-bookworm AS build

WORKDIR /app
ENV GOPROXY=https://goproxy.cn,direct GOSUMDB=sum.golang.google.cn GOTOOLCHAIN=local

# 先拷贝模块定义以利用构建缓存。
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# 纯 Go + CGO 无关构建，输出静态二进制。
RUN CGO_ENABLED=0 go build -o /app/muralpigment ./cmd/muralpigment

FROM docker.m.daocloud.io/library/alpine:3.20
COPY --from=build /app/muralpigment /app/muralpigment
ENTRYPOINT ["/app/muralpigment"]
# 默认运行自检，验证持久化与重启恢复后退出（评测入口）。
CMD ["--smoke-test"]
